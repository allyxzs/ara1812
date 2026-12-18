package main

// Local HTTP server, 127.0.0.1 only, standard library only.

import (
	"encoding/json"
	"net/http"
)

const portaPadrao = 18120
const versao = "1.0.0"

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			writeJSON(w, 404, map[string]interface{}{"ok": false, "error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{"ok": true, "agente": "ara1812", "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/build", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]interface{}{"ok": false, "error": "POST only"})
			return
		}
		var in TripInput
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1_000_000))
		if err := dec.Decode(&in); err != nil {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": "request body must be valid JSON"})
			return
		}
		res, err := BuildList(in)
		if err != nil {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}
