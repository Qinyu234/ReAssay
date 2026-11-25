package mcpserver

import (
	"encoding/json"
	"net/http"
)

func (s *Server) registerRoutes() {
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("GET /v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /v1/sessions", s.handleSessionsList)
	s.mux.HandleFunc("POST /v1/sessions", s.handleSessionsCreate)
	s.mux.HandleFunc("GET /v1/sessions/{id}", s.handleSessionGet)
	s.mux.HandleFunc("POST /v1/sessions/{id}/append", s.handleSessionAppend)
	s.mux.HandleFunc("POST /v1/sessions/{id}/send", s.handleSessionSend)
	s.mux.HandleFunc("POST /v1/sessions/{id}/kill", s.handleSessionKill)
}

func (s *Server) Handler() http.Handler { return s.recorder.Middleware("mcpserver", s.mux) }

func (s *Server) Token() string { return s.token }

func (s *Server) Close() error {
	var closeErr error
	if s.configurations != nil {
		if err := s.configurations.Close(); err != nil {
			closeErr = err
		}
	}
	if err := s.store.Close(); err != nil && closeErr == nil {
		closeErr = err
	}
	if err := s.recorder.Close(); err != nil && closeErr == nil {
		closeErr = err
	}
	return closeErr
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.store.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	head, err := s.chain.Head()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "root": s.world.Root(), "chain": head, "sessions": len(sessions),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
