package mcpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/codes"

	"reassay/store"
)

func (s *Server) handleSessionKill(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	id := r.PathValue("id")
	_, span := s.startSession(r.Context(), "kill", id, "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to read request body")
		writeError(w, http.StatusBadRequest, "failed to read request body: "+err.Error())
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "request body is not valid JSON")
			writeError(w, http.StatusBadRequest, "request body is not valid JSON: "+err.Error())
			return
		}
	}
	session, err := s.store.Load(id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "no such session")
		writeError(w, http.StatusNotFound, "no such session: "+id)
		return
	}
	span.SetAttributes(sessionAttributes(session.ID(), session.Header.Provider, session.Header.Model)...)
	if err := session.Kill(req.Reason); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "kill was not written to the session")
		if errors.Is(err, store.ErrKilled) {
			writeError(w, http.StatusConflict, "session has already been terminated")
			return
		}
		writeError(w, http.StatusInternalServerError, "kill was not written to the session: "+err.Error())
		return
	}
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusOK, map[string]any{
		"session": session.ID(), "killed": true, "reason": req.Reason,
	})
}
