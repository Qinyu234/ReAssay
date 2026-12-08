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

	if frames[0].ID <= 1 {
		t.Fatalf("frame id %d is not past the cursor's stream position", frames[0].ID)
	}
}

func TestSSEReplayFromHLCCursor(t *testing.T) {
	s := testServer(t)
	s.publishSeq(t, NotifySnapshotCommitted, 1, 100, 1)
	s.publishSeq(t, NotifySnapshotCommitted, 2, 100, 2)
	s.publishSeq(t, NotifySnapshotCommitted, 3, 200, 0)

	rec := s.getEvents(t, `{"hlc":{"wall_ms":100,"counter":1}}`)
	frames := parseSSE(t, rec.Body.String())
	if len(frames) < 2 {
		t.Fatalf("replayed %d frames, want at least 2: %+v", len(frames), frames)
	}

	for _, f := range frames {
		if f.HLC.WallMs == 100 && f.HLC.Counter == 1 {
			t.Fatalf("cursor event was replayed: %+v", f)
		}
	}
}

func TestSSEStreamDeltaIsNeverReplayed(t *testing.T) {
	s := testServer(t)
	s.publishSeq(t, NotifyContextAppended, 1, 100, 1)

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

func TestSSECursorAgedOutReportsGap(t *testing.T) {
	s := testServer(t)

	for i := 0; i < NotificationRingSize+10; i++ {
		s.publishSeq(t, NotifySessionChanged, int64(i+1), int64(1000+i), 1)
	}
	rec := s.getEvents(t, `{"seq":1}`)
	body := rec.Body.String()
	if !strings.Contains(body, eventGap) {
		t.Fatalf("aged-out cursor did not report %s:\n%s", eventGap, body)
	}
}

func TestSSEMalformedCursorIsTyped(t *testing.T) {
	s := testServer(t)
	rec := s.getEvents(t, `{"neither":true}`)
	env := decodeEnvelopeError(t, rec.Body.Bytes(), true)
	if env.Data.Err != ErrInvalidCursor {
		t.Fatalf("err = %q, want %q", env.Data.Err, ErrInvalidCursor)
	}
}

func TestSSERequiresAdminToken(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:53121/rpc/events", nil)
	req.Host = "127.0.0.1:53121"
	req.Header.Set(headerOrigin, "http://127.0.0.1:53121")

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

type sseFrame struct {
	ID   int64
	Name string
	Seq  int64
	HLC  Hlc
}

func (s *Server) publishSeq(t *testing.T, name string, seq, wallMs, counter int64) {
	t.Helper()
	data := mustJSON(map[string]any{"seq": seq})
	s.hub.Publish(name, data, &seq, &Hlc{WallMs: wallMs, Counter: counter})
}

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

	s.handleEvents(body, req)
	return rec
}

type cancelAfterReplay struct {
	rec    *httptest.ResponseRecorder
	cancel context.CancelFunc
	once   bool
}

func (c *cancelAfterReplay) Header() http.Header { return c.rec.Header() }

func (c *cancelAfterReplay) Write(p []byte) (int, error) { return c.rec.Write(p) }

func (c *cancelAfterReplay) WriteHeader(status int) { c.rec.WriteHeader(status) }

func (c *cancelAfterReplay) Flush() {
	c.rec.Flush()
	if !c.once {
		c.once = true
		c.cancel()
	}
}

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
