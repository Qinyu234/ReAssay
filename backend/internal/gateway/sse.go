package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// This file is GET /rpc/events: server-sent events carrying ids+HLC-only
// notifications (api_contract.md §2). The client is `fetch` + ReadableStream, never
// native EventSource (no auth header), so the admin token arrives as a bearer
// header exactly as it does for POST /rpc.
//
// Reconnect: the client re-sends `last_seen` (a Cursor) as a query parameter, or
// the SSE-standard `Last-Event-ID` header when the browser transport supplies one.
// A cursor that has aged out of the ring answers `gap: true` and no events — the
// contract's recovery is "re-query", never a silent partial replay.

// queryLastSeen is the cursor query parameter name.
const queryLastSeen = "last_seen"

// eventGap is the synthetic first event announcing that replay is impossible.
const eventGap = "replay.gap"

// handleEvents streams notifications for one connection.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, nil, newError(ErrBadEnvelope))
		return
	}
	// The stream is a read of the human plane: approval and session state are for
	// the operator's eyes only. Streams are never opened for an agent token.
	if err := s.authorizeStream(r); err != nil {
		writeError(w, http.StatusForbidden, nil, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		// SAFETY: SSE needs a flushable writer; without one the client would see
		// nothing until the connection closed. Refuse rather than fake it.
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

// authorizeStream accepts only the admin token; an agent has no business reading
// the operator's notification stream.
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

// writeEvent renders one SSE frame and reports whether it was written.
//
// The `id:` line is the hub's monotonic offset, so the browser's Last-Event-ID
// (and our own last_seen) name the same position. `data:` is one JSON line by
// construction (json.Marshal never emits a raw newline).
func (s *Server) writeEvent(w http.ResponseWriter, n Notification) bool {
	payload, err := eventPayload(n)
	if err != nil {
		s.log.Warn("gateway dropped unrenderable notification", "event", n.Name, "err", err)
		return true // keep the stream: one bad event must not kill the session
	}
	_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", n.ID, n.Name, payload)
	return err == nil
}

// eventPayload builds the JSON body: ids + HLC only, plus the event name.
func eventPayload(n Notification) ([]byte, error) {
	body, err := json.Marshal(map[string]any{"id": n.ID, "name": n.Name, "data": n.Data})
	if err != nil {
		return nil, fmt.Errorf("marshal notification: %w", err)
	}
	return body, nil
}

// parseCursorParam reads `last_seen` (JSON) or the Last-Event-ID header (a bare
// stream offset).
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
		// The header names a stream position directly (the SSE-standard resume
		// form), so it resolves as an offset rather than being matched against seq.
		return &Cursor{offset: &id}, nil
	}
	return nil, nil
}
