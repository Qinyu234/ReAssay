package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

const queryLastSeen = "last_seen"

const eventGap = "replay.gap"

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, nil, newError(ErrBadEnvelope))
		return
	}

	if err := s.authorizeStream(r); err != nil {
		writeError(w, http.StatusForbidden, nil, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		// SAFETY: SSE needs a flushable writer; without one the client would see

		writeError(w, http.StatusInternalServerError, nil, newError(ErrInternal))
		return
	}
	cursor, cursorErr := parseCursorParam(r)
	if cursorErr != nil {
		writeError(w, http.StatusOK, nil, cursorErr)
		return
	}

	header := w.Header()
	header.Set("Content-Type", contentTypeSSE)
	header.Set("Cache-Control", "no-store")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	events, gap := s.hub.Replay(cursor)
	if gap {
		s.writeEvent(w, Notification{Name: eventGap, Data: mustJSON(map[string]any{"reason": "cursor aged out; re-query"})})
	}
	for _, n := range events {
		s.writeEvent(w, n)
	}
	flusher.Flush()

	stream, cancel := s.hub.Subscribe()
	defer cancel()
	ticker := newKeepalive(s.sseWait)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case n := <-stream:
			if !s.writeEvent(w, n) {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) authorizeStream(r *http.Request) *Error {
	presented, ok := bearerToken(r.Header.Get(headerAuthorization))
	if !ok {
		return errorf(ErrUnauthenticated, "reason", "admin token required")
	}
	if !s.admin.Equal(presented) {
		return errorf(ErrUnauthenticated, "reason", "admin token rejected")
	}
	return nil
}

func (s *Server) writeEvent(w http.ResponseWriter, n Notification) bool {
	payload, err := eventPayload(n)
	if err != nil {
		s.log.Warn("gateway dropped unrenderable notification", "event", n.Name, "err", err)
		return true
	}
	_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", n.ID, n.Name, payload)
	return err == nil
}

func eventPayload(n Notification) ([]byte, error) {
	body, err := json.Marshal(map[string]any{"id": n.ID, "name": n.Name, "data": n.Data})
	if err != nil {
		return nil, fmt.Errorf("marshal notification: %w", err)
	}
	return body, nil
}

func parseCursorParam(r *http.Request) (*Cursor, *Error) {
	if raw := r.URL.Query().Get(queryLastSeen); raw != "" {
		var c Cursor
		if err := json.Unmarshal([]byte(raw), &c); err != nil {
			return nil, errorf(ErrInvalidCursor, "reason", "last_seen is not a cursor object")
		}
		if c.Hlc == nil && c.Seq == nil {
			return nil, errorf(ErrInvalidCursor, "reason", "last_seen has neither hlc nor seq")
		}
		return &c, nil
	}
	if raw := r.Header.Get("Last-Event-ID"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 0 {
			return nil, errorf(ErrInvalidCursor, "reason", "Last-Event-ID is not a stream offset")
		}

		return &Cursor{offset: &id}, nil
	}
	return nil, nil
}
