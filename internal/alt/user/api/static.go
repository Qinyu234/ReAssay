package api

import (
	"context"
	"html"
	"net/http"
	"strings"

	"reassay/internal/alt/user/telemetry"
	"reassay/web"
)

const tokenPlaceholder = "__REASSAY_TOKEN__"

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS().ReadFile("index.html")
	if err != nil {
		writeFailure(w, failure("internal", http.StatusInternalServerError, "The local page is unavailable."))
		return
	}
	page := strings.ReplaceAll(string(data), tokenPlaceholder, html.EscapeString(s.token))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(page))
	}
}

func (s *Server) serveAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" || strings.ContainsAny(name, "/\\") || strings.Contains(name, "..") {
		writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
		return
	}
	contentType := ""
	switch {
	case strings.HasSuffix(name, ".js"):
		contentType = "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		contentType = "text/css; charset=utf-8"
	default:
		writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
		return
	}
	data, err := web.FS().ReadFile(name)
	if err != nil {
		writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func traceparentValue(ctx context.Context) string {
	return telemetry.Traceparent(ctx)
}
