package api

import (
	"bytes"
	"html"
	"net/http"
	"strings"

	"reassay/web"
)

const tokenPlaceholder = "__REASSAY_TOKEN__"

func (s *Server) registerStaticRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", s.serveStatic)
	mux.HandleFunc("GET /index.html", s.serveStatic)
	mux.HandleFunc("GET /app.js", s.serveStatic)
	mux.HandleFunc("GET /styles.css", s.serveStatic)
}

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/", r.URL.Path == "/index.html":
		s.serveIndex(w)
	case r.URL.Path == "/app.js":
		writeAsset(w, "app.js", "text/javascript; charset=utf-8")
	case r.URL.Path == "/styles.css":
		writeAsset(w, "styles.css", "text/css; charset=utf-8")
	case strings.HasSuffix(r.URL.Path, ".css"):
		name := strings.TrimPrefix(r.URL.Path, "/")
		if _, err := web.FS().ReadFile(name); err != nil {
			writeAPIError(w, failureNotFound)
			return
		}
		writeAsset(w, name, "text/css; charset=utf-8")
	case strings.HasSuffix(r.URL.Path, ".js"):
		name := strings.TrimPrefix(r.URL.Path, "/")
		if strings.ContainsAny(name, "/\\") || strings.Contains(name, "..") {
			writeAPIError(w, failureNotFound)
			return
		}
		if _, err := web.FS().ReadFile(name); err != nil {
			writeAPIError(w, failureNotFound)
			return
		}
		writeAsset(w, name, "text/javascript; charset=utf-8")
	default:
		writeAPIError(w, failureNotFound)
	}
}

func (s *Server) serveIndex(w http.ResponseWriter) {
	data, err := web.FS().ReadFile("index.html")
	if err != nil {
		writeAPIError(w, failureInternal)
		return
	}
	data = bytes.ReplaceAll(data, []byte(tokenPlaceholder), []byte(html.EscapeString(s.token)))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func writeAsset(w http.ResponseWriter, name, contentType string) {
	data, err := web.FS().ReadFile(name)
	if err != nil {
		writeAPIError(w, failureInternal)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
