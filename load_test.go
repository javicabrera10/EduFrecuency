package main

import (
	"bytes"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

type testWire struct {
	c    *websocket.Conn
	lock sync.Mutex
}

func (w *testWire) write(v any) error { w.lock.Lock(); defer w.lock.Unlock(); return w.c.WriteJSON(v) }
func connectTest(t *testing.T, base, user, pass string) *testWire {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"user": user, "pass": pass})
	resp, err := http.Post(base+"/api/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("login: %s", resp.Status)
	}
	u, _ := url.Parse(base)
	h := http.Header{"Origin": []string{base}, "Cookie": []string{resp.Cookies()[0].String()}}
	ws, _, err := websocket.DefaultDialer.Dial("ws://"+u.Host+"/api/ws", h)
	if err != nil {
		t.Fatal(err)
	}
	return &testWire{c: ws}
}
func sessionDescription(pc *webrtc.PeerConnection, offer bool) (webrtc.SessionDescription, error) {
	var s webrtc.SessionDescription
	var e error
	if offer {
		s, e = pc.CreateOffer(nil)
	} else {
		s, e = pc.CreateAnswer(nil)
	}
	if e != nil {
		return s, e
	}
	done := webrtc.GatheringCompletePromise(pc)
	if e = pc.SetLocalDescription(s); e != nil {
		return s, e
	}
	<-done
	return *pc.LocalDescription(), nil
}
func TestFifteenSimulatedWebRTCListeners(t *testing.T) {
	var err error
	db, err = sql.Open("sqlite", "file:loadtest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`CREATE TABLE events(id INTEGER PRIMARY KEY, at TEXT,kind TEXT,detail TEXT)`); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	clients = map[string]*client{}
	sessions = map[string]string{}
	teacher = ""
	mu.Unlock()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", login)
	mux.HandleFunc("/api/ws", socket)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	broadcaster := connectTest(t, srv.URL, "profesor", "1234")
	defer broadcaster.c.Close()
	var hello msg
	if err = broadcaster.c.ReadJSON(&hello); err != nil {
		t.Fatal(err)
	}
	if err = broadcaster.write(msg{Type: "broadcast"}); err != nil {
		t.Fatal(err)
	}
	if err = broadcaster.c.ReadJSON(&hello); err != nil || hello.Type != "broadcasting" {
		t.Fatalf("broadcast: %v %+v", err, hello)
	}
	var tracksMu sync.Mutex
	tracks := []*webrtc.TrackLocalStaticSample{}
	var connMu sync.Mutex
	connections := []*webrtc.PeerConnection{}
	defer func() {
		connMu.Lock()
		defer connMu.Unlock()
		for _, p := range connections {
			p.Close()
		}
	}()
	addConn := func(p *webrtc.PeerConnection) { connMu.Lock(); connections = append(connections, p); connMu.Unlock() }
	var receivers atomic.Int32
	var packetCounts [15]atomic.Int32
	errs := make(chan error, 100)
	done := make(chan struct{})
	defer close(done)
	teacherPeers := map[string]*webrtc.PeerConnection{}
	go func() {
		for {
			var m msg
			if e := broadcaster.c.ReadJSON(&m); e != nil {
				return
			}
			switch m.Type {
			case "listener":
				pc, e := webrtc.NewPeerConnection(webrtc.Configuration{})
				if e != nil {
					errs <- e
					continue
				}
				addConn(pc)
				teacherPeers[m.From] = pc
				track, e := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "class")
				if e != nil {
					errs <- e
					continue
				}
				if _, e = pc.AddTrack(track); e != nil {
					errs <- e
					continue
				}
				tracksMu.Lock()
				tracks = append(tracks, track)
				tracksMu.Unlock()
				s, e := sessionDescription(pc, true)
				if e != nil {
					errs <- e
					continue
				}
				raw, _ := json.Marshal(s)
				if e = broadcaster.write(msg{Type: "offer", To: m.From, Data: raw}); e != nil {
					errs <- e
				}
			case "answer":
				if pc := teacherPeers[m.From]; pc != nil {
					var s webrtc.SessionDescription
					if e := json.Unmarshal(m.Data, &s); e != nil {
						errs <- e
					} else if e = pc.SetRemoteDescription(s); e != nil {
						errs <- e
					}
				}
			}
		}
	}()
	listeners := []*testWire{}
	defer func() {
		for _, w := range listeners {
			w.c.Close()
		}
	}()
	for i := 0; i < 15; i++ {
		w := connectTest(t, srv.URL, "alumno", "4321")
		listeners = append(listeners, w)
		var h msg
		if err = w.c.ReadJSON(&h); err != nil {
			t.Fatal(err)
		}
		if err = w.write(msg{Type: "listen"}); err != nil {
			t.Fatal(err)
		}
		go func(w *testWire, index int) {
			for {
				var m msg
				if e := w.c.ReadJSON(&m); e != nil {
					return
				}
				if m.Type != "offer" {
					continue
				}
				pc, e := webrtc.NewPeerConnection(webrtc.Configuration{})
				if e != nil {
					errs <- e
					return
				}
				addConn(pc)
				var once sync.Once
				pc.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
					for {
						if _, _, e := track.ReadRTP(); e != nil {
							return
						}
						packetCounts[index].Add(1)
						once.Do(func() { receivers.Add(1) })
					}
				})
				var s webrtc.SessionDescription
				if e = json.Unmarshal(m.Data, &s); e != nil {
					errs <- e
					return
				}
				if e = pc.SetRemoteDescription(s); e != nil {
					errs <- e
					return
				}
				answer, e := sessionDescription(pc, false)
				if e != nil {
					errs <- e
					return
				}
				raw, _ := json.Marshal(answer)
				if e = w.write(msg{Type: "answer", To: m.From, Data: raw}); e != nil {
					errs <- e
					return
				}
			}
		}(w, i)
	}
	deadline := time.After(35 * time.Second)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			tracksMu.Lock()
			for _, track := range tracks {
				_ = track.WriteSample(media.Sample{Data: []byte{0xf8, 0xff, 0xfe}, Duration: 20 * time.Millisecond})
			}
			tracksMu.Unlock()
			if receivers.Load() == 15 {
				minimum := int32(1000000)
				for i := range packetCounts {
					if n := packetCounts[i].Load(); n < minimum {
						minimum = n
					}
				}
				if minimum >= 250 {
					t.Logf("15/15 clientes WebRTC simulados recibieron al menos %d paquetes Opus cada uno", minimum)
					return
				}
			}
		case e := <-errs:
			t.Fatal(e)
		case <-deadline:
			t.Fatal(fmt.Sprintf("solo %d/15 receptores recibieron RTP", receivers.Load()))
		}
	}
}

func TestCertificateMatchesHost(t *testing.T) {
	dir := t.TempDir() + "/certs"
	if err := createCertificates(dir, "192.168.1.10"); err != nil {
		t.Fatal(err)
	}
	caPEM, err := os.ReadFile(dir + "/ca.pem")
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("CA inválida")
	}
	certPEM, err := os.ReadFile(dir + "/server.pem")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	if block == nil {
		t.Fatal("certificado inválido")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = cert.Verify(x509.VerifyOptions{Roots: pool, DNSName: "192.168.1.10"}); err != nil {
		t.Fatal(err)
	}
	if _, err = cert.Verify(x509.VerifyOptions{Roots: pool, DNSName: "192.168.1.11"}); err == nil {
		t.Fatal("se aceptó una IP distinta")
	}
	if err = createCertificates(dir, "192.168.1.10"); err == nil {
		t.Fatal("se sobrescribieron certificados existentes")
	}
}
