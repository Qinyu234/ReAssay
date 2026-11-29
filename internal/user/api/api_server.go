package api

import (
	"net/http"
	"time"
)

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) buildHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/system", s.handleSystem)
	s.registerWorkspaceRoutes(mux)
	s.registerProjectRoutes(mux)
	s.registerConfigurationRoutes(mux)
	s.registerSessionRoutes(mux)
	s.registerExtendedRoutes(mux)
	s.registerStaticRoutes(mux)
	return securityHeaders(hostGuard(s.authenticate(requestGuard(mux))))
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		Status  string `json:"status"`
		Version string `json:"version"`
		Time    string `json:"time"`
	}{
		Status:  "ok",
		Version: s.version,
		Time:    time.Now().UTC().Format(time.RFC3339Nano),
	})
}

func (s *Server) handleSystem(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		Version       string `json:"version"`
		TokenRequired bool   `json:"token_required"`
	}{
		Version:       s.version,
		TokenRequired: true,
	})
}
