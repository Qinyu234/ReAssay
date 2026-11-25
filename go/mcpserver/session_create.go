package mcpserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/codes"
)

func (s *Server) handleSessionsCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	_, span := s.startSession(r.Context(), "new", "", "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to read request body")
		writeError(w, http.StatusBadRequest, "failed to read request body: "+err.Error())
		return
	}
	var req createSessionRequest
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "request body is not valid JSON")
			writeError(w, http.StatusBadRequest, "request body is not valid JSON: "+err.Error())
			return
		}
	}
	cwd := strings.TrimSpace(req.Cwd)
	if cwd == "" {
		cwd = s.world.Root()
	}
	provider := firstNonEmpty(strings.TrimSpace(req.Provider), s.modelProvider)
	model := firstNonEmpty(strings.TrimSpace(req.Model), s.modelModel)
	if strings.TrimSpace(provider) == "" || strings.TrimSpace(model) == "" {
		span.SetStatus(codes.Error, "missing provider/model")
		writeError(w, http.StatusBadRequest, "missing provider/model: supply it in the request, or pass defaults to mcpserver with -provider / -model-name")
		return
	}
	span.SetAttributes(sessionAttributes("", provider, model)...)
	session, err := s.store.Create(cwd, provider, model)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create session")
		writeError(w, http.StatusInternalServerError, "failed to create session: "+err.Error())
		return
	}
	span.SetAttributes(sessionAttributes(session.Header.ID, "", "")...)
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusCreated, viewSession(session))
}
