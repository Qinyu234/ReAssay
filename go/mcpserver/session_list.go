package mcpserver

import "net/http"

func (s *Server) handleSessionsList(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	sessions, err := s.store.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]sessionSummary, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, summarizeSession(session))
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (s *Server) handleSessionGet(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	id := r.PathValue("id")
	session, err := s.store.Load(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such session: "+id)
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}
