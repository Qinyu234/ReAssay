package mcpserver

import (
	"context"
	"errors"
	"net/http"

	"reassay/store"
	"reassay/telemetry"
)

func appendFailure(err error) *runFailure {
	if errors.Is(err, store.ErrKilled) {
		return &runFailure{Status: http.StatusConflict, Err: err, Message: "session has already been terminated"}
	}
	return &runFailure{Status: http.StatusInternalServerError, Err: err, Message: "failed to write to the session: " + err.Error()}
}

func (s *Server) eventMaker(ctx context.Context, session *store.Session) func(store.Event) store.Event {
	lastID := store.LastID(session.Events)
	return func(event store.Event) store.Event {
		event.ID = store.NewID()
		event.Parent = lastID
		if event.Time == 0 {
			event.Time = s.now().UnixMilli()
		}
		if event.TraceID == "" {
			event.TraceID, event.SpanID = telemetry.TraceIDs(ctx)
		}
		lastID = event.ID
		return event
	}
}
