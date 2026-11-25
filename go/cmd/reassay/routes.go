package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (h *apiHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		h.static.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "mutation endpoints are not available in this read-only prototype")
		return
	}
	switch r.URL.Path {
	case "/api/health":
		writeJSON(w, r, http.StatusOK, map[string]any{"ok": true, "mode": "read-only"})
	case "/api/workspace":
		h.workspace(w, r)
	case "/api/file":
		h.file(w, r)
	case "/api/brief":
		writeJSON(w, r, http.StatusOK, sampleBrief())
	case "/api/assay":
		writeJSON(w, r, http.StatusOK, sampleAssay())
	default:
		writeError(w, http.StatusNotFound, "unknown API route")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, nil, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if r != nil && r.Method == http.MethodHead {
		return
	}
	_ = json.NewEncoder(w).Encode(value)
}
