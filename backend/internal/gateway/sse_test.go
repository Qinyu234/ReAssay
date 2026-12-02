package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// This file pins /rpc/events reconnect semantics (api_contract.md §2): the client
// re-sends `last_seen: {hlc?, seq?}` and the server replays everything after it;
// stream.delta is never replayed; a cursor older than the retained window reports a
// gap instead of silently skipping.

// TestSSEReplayFromSeqCursor is the reconnect contract test: publish three events,
// reconnect with the first event's seq, and assert exactly the later two arrive.
func TestSSEReplayFromSeqCursor(t *testing.T) {
	s := testServer(t)
	s.publishSeq(t, NotifySessionChanged, 1, 100, 1)
	s.publishSeq(t, NotifyContextAppended, 2, 200, 1)
	s.publishSeq(t, NotifyContextAppended, 3, 300, 1)

	rec := s.getEvents(t, `{"seq":1}`)
	frames := parseSSE(t, rec.Body.String())
	if len(frames) != 2 {
		t.Fatalf("replayed %d frames, want 2: %+v", len(frames), frames)
	}
	if frames[0].Name != NotifyContextAppended || frames[0].Seq != 2 {
		t.Fatalf("first replayed frame = %+v, want context.event_appended seq=2", frames[0])
	}
	if frames[1].Seq != 3 {
		t.Fatalf("second replayed frame seq = %d, want 3", frames[1].Seq)
	}
	// SSE ids are the stream offsets, so Last-Event-ID can resume from any frame.
	if frames[0].ID <= 1 {
		t.Fatalf("frame id %d is not past the cursor's stream position", frames[0].ID)
	}
}

// TestSSEReplayFromHLCCursor asserts the HLC form of the cursor works: an HLC
// cursor replays everything strictly after that instant, in (wall, counter) order.
func TestSSEReplayFromHLCCursor(t *testing.T) {
	s := testServer(t)
	s.publishSeq(t, NotifySnapshotCommitted, 1, 100, 1)
	s.publishSeq(t, NotifySnapshotCommitted, 2, 100, 2) // same wall, later counter
	s.publishSeq(t, NotifySnapshotCommitted, 3, 200, 0)

	rec := s.getEvents(t, `{"hlc":{"wall_ms":100,"counter":1}}`)
	frames := parseSSE(t, rec.Body.String())
	if len(frames) < 2 {
		t.Fatalf("replayed %d frames, want at least 2: %+v", len(frames), frames)
	}
	// (100,2) and (200,0) must both be replayed; (100,1) must not.
	for _, f := range frames {
		if f.HLC.WallMs == 100 && f.HLC.Counter == 1 {
			t.Fatalf("cursor event was replayed: %+v", f)
		}
	}
}

// TestSSEStreamDeltaIsNeverReplayed is the ephemeral-event rule. A subscriber that
// missed a delta must learn about it through context.event_appended, never through
// a replayed delta.
func TestSSEStreamDeltaIsNeverReplayed(t *testing.T) {
	s := testServer(t)
	s.publishSeq(t, NotifyContextAppended, 1, 100, 1)
	// stream.delta carries no seq: it is live-only by contract.
	s.hub.Publish(NotifyStreamDelta, json.RawMessage(`{"context_id":"c1","delta":"x"}`), nil, &Hlc{WallMs: 150, Counter: 0})
	s.publishSeq(t, NotifyContextAppended, 2, 200, 1)

	rec := s.getEvents(t, `{"seq":1}`)
	frames := parseSSE(t, rec.Body.String())
	for _, f := range frames {
		if f.Name == NotifyStreamDelta {
			t.Fatalf("stream.delta was replayed: %+v", f)
		}
	}
	if len(frames) != 1 || frames[0].Seq != 2 {
		t.Fatalf("replay = %+v, want exactly the seq=2 context.event_appended", frames)
	}
}

// TestSSECursorAgedOutReportsGap asserts the "re-query" recovery: a cursor before
// the retained window yields a replay.gap frame, never a partial replay.
func TestSSECursorAgedOutReportsGap(t *testing.T) {
	s := testServer(t)
	// Publish past the ring so offset 1 falls out.
	for i := 0; i < NotificationRingSize+10; i++ {
		s.publishSeq(t, NotifySessionChanged, int64(i+1), int64(1000+i), 1)
	}
	rec := s.getEvents(t, `{"seq":1}`)
	body := rec.Body.String()
	if !strings.Contains(body, eventGap) {
		t.Fatalf("aged-out cursor did not report %s:\n%s", eventGap, body)
	}
}

// TestSSEMalformedCursorIsTyped asserts an unparsable last_seen is a typed error,
// not a silent "from now" (which would silently lose events).
func TestSSEMalformedCursorIsTyped(t *testing.T) {
	s := testServer(t)
	rec := s.getEvents(t, `{"neither":true}`)
	env := decodeEnvelopeError(t, rec.Body.Bytes(), true)
	if env.Data.Err != ErrInvalidCursor {
		t.Fatalf("err = %q, want %q", env.Data.Err, ErrInvalidCursor)
	}
}

// TestSSERequiresAdminToken asserts the stream is human-plane only.
func TestSSERequiresAdminToken(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:53121/rpc/events", nil)
	req.Host = "127.0.0.1:53121"
	req.Header.Set(headerOrigin, "http://127.0.0.1:53121")
	// No Authorization header.
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("unauthenticated stream status = %d, want 403", rec.Code)
	}
	env := decodeEnvelopeError(t, rec.Body.Bytes(), true)
	if env.Data.Err != ErrUnauthenticated {
		t.Fatalf("err = %+v, want %s", env.Data.Err, ErrUnauthenticated)
	}
}

// ------------------------------------------------------------------- helpers --

// sseFrame is one parsed SSE frame.
type sseFrame struct {
	ID   int64
	Name string
	Seq  int64
	HLC  Hlc
}

// publishSeq publishes an event carrying both a seq and an HLC.
func (s *Server) publishSeq(t *testing.T, name string, seq, wallMs, counter int64) {
	t.Helper()
	data := mustJSON(map[string]any{"seq": seq})
	s.hub.Publish(name, data, &seq, &Hlc{WallMs: wallMs, Counter: counter})
}

// getEvents drives GET /rpc/events with an optional last_seen cursor and returns a
// recorder holding whatever the handler wrote. The handler streams forever after its
// replay, so the helper cancels the request context as soon as the synchronous part
// has run.
func (s *Server) getEvents(t *testing.T, lastSeen string) *httptest.ResponseRecorder {
	t.Helper()
	target := "http://127.0.0.1:53121/rpc/events"
	if lastSeen != "" {
		target += "?" + url.Values{queryLastSeen: []string{lastSeen}}.Encode()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, target, nil).WithContext(ctx)
	req.Host = "127.0.0.1:53121"
	req.Header.Set(headerOrigin, "http://127.0.0.1:53121")
	req.Header.Set(headerAuthorization, bearerPrefix+s.admin.String())

	rec := httptest.NewRecorder()
	body := &cancelAfterReplay{rec: rec, cancel: cancel}
	// The replay phase finishes before the handler blocks on its select loop; the
	// writer cancels the context on the first flush, which is the end of replay.
	s.handleEvents(body, req)
	return rec
}

// cancelAfterReplay is a ResponseWriter that cancels the request once the replay
// phase has flushed, so the handler's select loop returns immediately.
type cancelAfterReplay struct {
	rec    *httptest.ResponseRecorder
	cancel context.CancelFunc
	once   bool
}

// Header implements http.ResponseWriter.
func (c *cancelAfterReplay) Header() http.Header { return c.rec.Header() }

// Write implements http.ResponseWriter.
func (c *cancelAfterReplay) Write(p []byte) (int, error) { return c.rec.Write(p) }

// WriteHeader implements http.ResponseWriter.
func (c *cancelAfterReplay) WriteHeader(status int) { c.rec.WriteHeader(status) }

// Flush implements http.Flusher. It cancels the request context after the first
// flush — the end of the replay phase — so the handler's select loop exits instead
// of blocking on the keepalive ticker.
func (c *cancelAfterReplay) Flush() {
	c.rec.Flush()
	if !c.once {
		c.once = true
		c.cancel()
	}
}

// parseSSE extracts the id/event/data triples from an SSE body, skipping comment
// (keepalive) frames.
func parseSSE(t *testing.T, body string) []sseFrame {
	t.Helper()
	var out []sseFrame
	for _, block := range strings.Split(body, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" || strings.HasPrefix(block, ":") {
			continue
		}
		var (
			frame sseFrame
			data  string
			seen  bool
		)
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "id: "):
				frame.ID = parseInt64(t, strings.TrimPrefix(line, "id: "))
			case strings.HasPrefix(line, "event: "):
				frame.Name = strings.TrimPrefix(line, "event: ")
				seen = true
			case strings.HasPrefix(line, "data: "):
				data = strings.TrimPrefix(line, "data: ")
			}
		}
		if !seen {
			continue
		}
		if data != "" {
			var payload struct {
				Seq  int64 `json:"seq"`
				Data struct {
					Seq int64 `json:"seq"`
				} `json:"data"`
				HLC *Hlc `json:"hlc"`
			}
			if err := json.Unmarshal([]byte(data), &payload); err == nil {
				frame.Seq = payload.Seq
				if frame.Seq == 0 {
					frame.Seq = payload.Data.Seq
				}
				if payload.HLC != nil {
					frame.HLC = *payload.HLC
				}
			}
		}
		out = append(out, frame)
	}
	return out
}

// parseInt64 parses a decimal id, failing the test on garbage.
func parseInt64(t *testing.T, s string) int64 {
	t.Helper()
	var n int64
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			t.Fatalf("id %q is not decimal", s)
		}
		n = n*10 + int64(s[i]-'0')
	}
	return n
}
