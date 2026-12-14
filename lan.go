package main

import (
	"encoding/json"
	"net"
	"net/http"
	"time"

	"github.com/skip2/go-qrcode"
)

// localAddresses enumera direcciones IPv4 privadas y prioriza la ruta activa.
// Las demás interfaces siguen disponibles para que el usuario elija su red.
func localAddresses() []string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var ips []string
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			ip, _, err := net.ParseCIDR(address.String())
			if err != nil {
				continue
			}
			ip = ip.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			v := ip.String()
			seen := false
			for _, prev := range ips {
				if prev == v {
					seen = true
					break
				}
			}
			if !seen {
				ips = append(ips, v)
			}
		}
	}
	if conn, err := net.DialTimeout("udp", "192.0.2.1:9", 200*time.Millisecond); err == nil {
		preferred := conn.LocalAddr().(*net.UDPAddr).IP.String()
		conn.Close()
		for i, ip := range ips {
			if ip == preferred {
				ips[0], ips[i] = ips[i], ips[0]
				break
			}
		}
	}
	return ips
}
func lanAddresses(w http.ResponseWriter, r *http.Request) {
	if !mustRole(w, r, "profesor") {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	list := localAddresses()
	if list == nil {
		list = []string{}
	}
	json.NewEncoder(w).Encode(list)
}
func qr(w http.ResponseWriter, r *http.Request) {
	if !mustRole(w, r, "profesor") {
		return
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	if ip := r.URL.Query().Get("ip"); ip != "" {
		allowed := false
		for _, v := range localAddresses() {
			if v == ip {
				allowed = true
				break
			}
		}
		if !allowed {
			http.Error(w, "Dirección local inválida", 400)
			return
		}
		_, port, err := net.SplitHostPort(r.Host)
		if err != nil {
			if scheme == "https" {
				port = "443"
			} else {
				port = "80"
			}
		}
		host = net.JoinHostPort(ip, port)
	}
	png, err := qrcode.Encode(scheme+"://"+host, qrcode.Medium, 256)
	if err != nil {
		http.Error(w, "Error creando QR", 500)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(png)
}
