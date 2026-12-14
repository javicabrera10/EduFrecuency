package main

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	_ "modernc.org/sqlite"
)

//go:embed web/*
var files embed.FS
var db *sql.DB
var dataDir string

// mu protege las sesiones, los clientes y el identificador del profesor.
var mu sync.Mutex
var clients = map[string]*client{}
var sessions = map[string]string{}
var eventCount atomic.Uint64
var teacher string
var up = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && u.Host == r.Host
}}

type client struct {
	id, role string
	ws       *websocket.Conn
	lock     sync.Mutex
}
type msg struct {
	To   string          `json:"to,omitempty"`
	From string          `json:"from,omitempty"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

func (c *client) send(v any) { c.lock.Lock(); defer c.lock.Unlock(); _ = c.ws.WriteJSON(v) }
func token() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// event guarda eventos operativos sin contraseñas y limita periódicamente su cantidad.
func event(kind, detail string) {
	if len(detail) > 500 {
		detail = detail[:500]
	}
	if _, e := db.Exec("INSERT INTO events(at,kind,detail) VALUES(?,?,?)", time.Now().UTC().Format(time.RFC3339), kind, detail); e != nil {
		log.Print(e)
	}
	if eventCount.Add(1)%100 == 0 {
		if _, err := db.Exec("DELETE FROM events WHERE id <= (SELECT id FROM events ORDER BY id DESC LIMIT 1 OFFSET 9999)"); err != nil {
			log.Print(err)
		}
	}
}
func role(r *http.Request) string {
	c, e := r.Cookie("ra_session")
	if e != nil {
		return ""
	}
	mu.Lock()
	defer mu.Unlock()
	return sessions[c.Value]
}
func mustRole(w http.ResponseWriter, r *http.Request, want string) bool {
	v := role(r)
	if v == "" || (want != "" && v != want) {
		http.Error(w, "No autorizado", 401)
		return false
	}
	return true
}

// login crea una sesión temporal; las credenciales compartidas son solo para pruebas.
func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método inválido", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var p struct {
		User string `json:"user"`
		Pass string `json:"pass"`
	}
	if json.NewDecoder(r.Body).Decode(&p) != nil {
		http.Error(w, "Datos inválidos", 400)
		return
	}
	v := ""
	if p.User == "profesor" && subtle.ConstantTimeCompare([]byte(p.Pass), []byte("1234")) == 1 {
		v = "profesor"
	}
	if p.User == "alumno" && subtle.ConstantTimeCompare([]byte(p.Pass), []byte("4321")) == 1 {
		v = "alumno"
	}
	if v == "" {
		http.Error(w, "Usuario o contraseña incorrectos", 401)
		return
	}
	t := token()
	mu.Lock()
	sessions[t] = v
	mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "ra_session", Value: t, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil})
	event("login", v)
	json.NewEncoder(w).Encode(map[string]string{"role": v})
}
func openBrowser(address string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	case "darwin":
		cmd = exec.Command("open", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	return cmd.Start()
}

func existingRadioAula() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:8443/")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return err == nil && resp.StatusCode == http.StatusOK && strings.Contains(string(body), "<title>Radio Aula MVP</title>")
}

func main() {
	initCert := flag.String("init-cert", "", "crear certificados en carpeta nueva")
	host := flag.String("host", "", "IP o nombre DNS del servidor local para certificados")
	addr := flag.String("listen", ":8443", "dirección de escucha")
	cert := flag.String("cert", "", "certificado HTTPS confiable")
	key := flag.String("key", "", "clave HTTPS")
	flag.StringVar(&dataDir, "data", "radio-aula-data", "directorio de datos")
	flag.Parse()
	if *initCert != "" {
		if err := createCertificates(*initCert, *host); err != nil {
			log.Fatal(err)
		}
		log.Printf("Certificados creados en %s; instalá solo ca.pem en cada dispositivo. Protegé las claves privadas.", *initCert)
		return
	}
	if e := os.MkdirAll(filepath.Join(dataDir, "recordings"), 0700); e != nil {
		log.Fatal(e)
	}
	var e error
	db, e = sql.Open("sqlite", filepath.Join(dataDir, "radio-aula.db"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	_, e = db.Exec(`CREATE TABLE IF NOT EXISTS events(id INTEGER PRIMARY KEY,at TEXT,kind TEXT,detail TEXT); CREATE TABLE IF NOT EXISTS recordings(id INTEGER PRIMARY KEY,name TEXT,created TEXT,size INTEGER);`)
	if e != nil {
		log.Fatal(e)
	}
	http.HandleFunc("/api/login", login)
	http.HandleFunc("/api/ws", socket)
	http.HandleFunc("/api/recordings", recordings)
	http.HandleFunc("/api/logs", logs)
	http.HandleFunc("/api/qr", qr)
	http.HandleFunc("/api/lan-addresses", lanAddresses)
	http.HandleFunc("/audio/", download)
	http.Handle("/", http.FileServer(http.FS(mustSub())))
	if (*cert == "") != (*key == "") {
		log.Fatal("Debés especificar tanto -cert como -key")
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		if len(os.Args) == 1 && existingRadioAula() {
			log.Print("Radio Aula ya está en ejecución; abriendo el panel existente")
			if err := openBrowser("http://localhost:8443/"); err != nil {
				log.Printf("Abrí http://localhost:8443/ en tu navegador: %v", err)
			}
			return
		}
		log.Fatalf("No se pudo iniciar el servidor en %s: %v", *addr, err)
	}
	log.Printf("Escuchando en %s; datos en %s", *addr, dataDir)
	if len(os.Args) == 1 {
		if err := openBrowser("http://localhost:8443/"); err != nil {
			log.Printf("Abrí http://localhost:8443/ en tu navegador: %v", err)
		}
	}
	server := &http.Server{}
	if *cert != "" {
		log.Fatal(server.ServeTLS(listener, *cert, *key))
	}
	log.Print("AVISO: HTTP solo permite micrófono desde localhost; use HTTPS confiable para teléfonos.")
	log.Fatal(server.Serve(listener))
}

func mustSub() fs.FS {
	f, e := fs.Sub(files, "web")
	if e != nil {
		panic(e)
	}
	return f
}
