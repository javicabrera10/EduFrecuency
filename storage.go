package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// recordings lista metadatos o guarda un archivo completo enviado por el profesor.
// El navegador conserva el audio en memoria hasta que finaliza la transmisión.
func recordings(w http.ResponseWriter, r *http.Request) {
	if !mustRole(w, r, "profesor") {
		return
	}
	if r.Method == "GET" {
		rows, e := db.Query("SELECT id,name,created,size FROM recordings ORDER BY id DESC LIMIT 200")
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		defer rows.Close()
		a := []map[string]any{}
		for rows.Next() {
			var id, size int64
			var name, created string
			rows.Scan(&id, &name, &created, &size)
			a = append(a, map[string]any{"id": id, "name": name, "created": created, "size": size})
		}
		json.NewEncoder(w).Encode(a)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Método inválido", 405)
		return
	}
	ext := ".webm"
	if strings.Contains(r.Header.Get("Content-Type"), "mp4") {
		ext = ".mp4"
	}
	name := time.Now().UTC().Format("20060102-150405") + "-" + token()[:8] + ext
	f, e := os.Create(filepath.Join(dataDir, "recordings", name))
	if e != nil {
		http.Error(w, "No se pudo crear grabación", 500)
		return
	}
	n, e := io.Copy(f, io.LimitReader(r.Body, (512<<20)+1))
	closeErr := f.Close()
	if e != nil || closeErr != nil || n > 512<<20 {
		os.Remove(filepath.Join(dataDir, "recordings", name))
		http.Error(w, "Error guardando grabación", 500)
		return
	}
	_, e = db.Exec("INSERT INTO recordings(name,created,size) VALUES(?,?,?)", name, time.Now().UTC().Format(time.RFC3339), n)
	if e != nil {
		os.Remove(filepath.Join(dataDir, "recordings", name))
		http.Error(w, "Error registrando grabación", 500)
		return
	}
	event("grabacion_guardada", fmt.Sprint(n))
	w.WriteHeader(201)
}

// download permite al profesor abrir únicamente archivos del directorio de grabaciones.
func download(w http.ResponseWriter, r *http.Request) {
	if !mustRole(w, r, "profesor") {
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/audio/")
	if filepath.Base(name) != name || name == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(dataDir, "recordings", name))
}
func logs(w http.ResponseWriter, r *http.Request) {
	if !mustRole(w, r, "profesor") {
		return
	}
	rows, e := db.Query("SELECT at,kind,detail FROM events ORDER BY id DESC LIMIT 200")
	if e != nil {
		http.Error(w, e.Error(), 500)
		return
	}
	defer rows.Close()
	a := []map[string]string{}
	for rows.Next() {
		var at, k, d string
		rows.Scan(&at, &k, &d)
		a = append(a, map[string]string{"at": at, "kind": k, "detail": d})
	}
	json.NewEncoder(w).Encode(a)
}
