package main

import "net/http"

// socket coordina una sala local: intercambia mensajes de WebRTC, no audio.
// Solo el profesor activo puede iniciar o finalizar la transmisión.
func socket(w http.ResponseWriter, r *http.Request) {
	v := role(r)
	if v == "" {
		http.Error(w, "No autorizado", 401)
		return
	}
	ws, e := up.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	c := &client{id: token(), role: v, ws: ws}
	mu.Lock()
	clients[c.id] = c
	mu.Unlock()
	defer func() {
		mu.Lock()
		delete(clients, c.id)
		was := teacher == c.id
		if was {
			teacher = ""
		}
		list := make([]*client, 0, len(clients))
		for _, x := range clients {
			list = append(list, x)
		}
		mu.Unlock()
		ws.Close()
		if was {
			for _, x := range list {
				x.send(msg{Type: "ended"})
			}
			event("transmision_fin", "conexión cerrada")
		} else {
			event("desconexion", v)
		}
	}()
	c.send(msg{Type: "hello", From: c.id})
	for {
		var m msg
		if e := ws.ReadJSON(&m); e != nil {
			return
		}
		switch m.Type {
		case "broadcast":
			if v != "profesor" {
				continue
			}
			mu.Lock()
			if teacher != "" && teacher != c.id {
				mu.Unlock()
				c.send(msg{Type: "busy"})
				continue
			}
			teacher = c.id
			mu.Unlock()
			event("transmision_inicio", "")
			c.send(msg{Type: "broadcasting"})
		case "listen":
			mu.Lock()
			target := clients[teacher]
			mu.Unlock()
			if target == nil {
				c.send(msg{Type: "offline"})
			} else {
				target.send(msg{Type: "listener", From: c.id})
			}
		case "offer", "answer", "ice":
			mu.Lock()
			target := clients[m.To]
			senderTeacher := teacher == c.id
			targetTeacher := m.To == teacher
			mu.Unlock()
			if target != nil && (senderTeacher || targetTeacher) {
				target.send(msg{Type: m.Type, From: c.id, Data: m.Data})
			}
		case "stop":
			mu.Lock()
			is := teacher == c.id
			if is {
				teacher = ""
			}
			list := make([]*client, 0, len(clients))
			for _, x := range clients {
				list = append(list, x)
			}
			mu.Unlock()
			if is {
				for _, x := range list {
					x.send(msg{Type: "ended"})
				}
				event("transmision_fin", "finalizada")
			}
		}
	}
}
