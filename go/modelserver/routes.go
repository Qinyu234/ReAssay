package modelserver

import "net/http"

func (s *Server) registerRoutes() {
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("GET /v1/health", s.handleHealth)
	s.mux.HandleFunc("POST /v1/chat", s.handleChat)
	s.mux.HandleFunc("POST /v1/catalog", s.handleCatalog)
	s.mux.HandleFunc("GET /v1/usage", s.handleUsage)
	s.mux.HandleFunc("POST /v1/sessions", s.handleSessionCreate)
	s.mux.HandleFunc("GET /v1/sessions/search", s.handleSessionSearch)
	s.mux.HandleFunc("GET /v1/sessions/{id}", s.handleSessionRead)
	s.mux.HandleFunc("POST /v1/sessions/{id}/append", s.handleSessionAppend)
	s.mux.HandleFunc("POST /v1/sessions/{id}/kill", s.handleSessionKill)
	s.mux.HandleFunc("POST /v1/sessions/{id}/send", s.handleSessionSend)
}
