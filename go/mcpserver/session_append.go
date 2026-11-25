package mcpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go.opentelemetry.io/otel/codes"

	"reassay/store"
	"reassay/telemetry"
)

func (s *Server) handleSessionAppend(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	id := r.PathValue("id")
	ctx, span := s.startSession(r.Context(), "append", id, "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to read request body")
		writeError(w, http.StatusBadRequest, "failed to read request body: "+err.Error())
		return
	}
	var event store.Event
	if err := json.Unmarshal(body, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "request body is not valid JSON")
		writeError(w, http.StatusBadRequest, "request body is not valid JSON: "+err.Error())
		return
	}
	if event.Seq != 0 {
		span.SetStatus(codes.Error, "seq is assigned by the server")
		writeError(w, http.StatusBadRequest, "seq is assigned by the server and must be 0 in the request")
		return
	}
	if event.Type == "kill" {
		span.SetStatus(codes.Error, "kill cannot go through append")
		writeError(w, http.StatusBadRequest, "kill must go through /v1/sessions/{id}/kill")
		return
	}
	session, err := s.store.Load(id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "no such session")
		writeError(w, http.StatusNotFound, "no such session: "+id)
		return
	}
	span.SetAttributes(sessionAttributes(session.ID(), session.Header.Provider, session.Header.Model)...)
	event.Time = s.now().UnixMilli()
	event.TraceID, event.SpanID = telemetry.TraceIDs(ctx)
	if err := session.Append(event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "event was not written to the session")
		if errors.Is(err, store.ErrKilled) {
			writeError(w, http.StatusConflict, "session has already been terminated")
			return
		}
		writeError(w, http.StatusInternalServerError, "event was not written to the session: "+err.Error())
		return
	}
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusOK, session.Events[len(session.Events)-1])
}
