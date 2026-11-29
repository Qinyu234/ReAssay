package hybrid

import (
	"strings"
	"testing"
)

func sendBody(key, content, seqKey string) func(*session) string {
	return func(s *session) string {
		return requestBody(map[string]any{
			"expected_seq":           s.number(seqKey),
			"idempotency_key":        key,
			"configuration_id":       s.id("cfg"),
			"configuration_revision": 1,
			"workspace_id":           s.id("ws"),
			"content":                content,
		})
	}
}

func TestHybridSessionLifecycle(t *testing.T) {
	steps := []step{
		{name: "register_ws", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return requestBody(map[string]string{"name": "session-ws", "root": s.impl.work})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) { capture(t, s, res, "ws", "id") }},
		{name: "create_config", method: "POST", path: literalPath("/api/configurations"), body: bodyOf(revisionBody("session-config", validRevision())), wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			capture(t, s, res, "cfg", "id")
		}},
		{name: "create_session", method: "POST", path: literalPath("/api/sessions"), body: func(s *session) string {
			return requestBody(map[string]any{"title": "session-lifecycle", "workspace_id": s.id("ws")})
		}, wantStatus: 201, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "title", "session-lifecycle")
			expectField(t, res, "state", "active")
			capture(t, s, res, "ses", "id")
		}},
		{name: "get_session", method: "GET", path: sessionPath("ses", ""), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "id", s.id("ses"))
		}},
		{name: "stale_append", method: "POST", path: sessionPath("ses", "/append"), body: bodyOf(`{"expected_seq":0,"kind":"note","content":"stale"}`), wantStatus: 409, wantCode: "stale"},
		{name: "append_note", method: "POST", path: sessionPath("ses", "/append"), body: bodyOf(`{"expected_seq":1,"kind":"note","content":"needle alpha"}`), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			captureNumber(t, s, res, "seq", "seq")
		}},
		{name: "append_invalid_kind", method: "POST", path: sessionPath("ses", "/append"), body: bodyOf(`{"expected_seq":2,"kind":"bogus","content":"x"}`), wantStatus: 400, wantCode: "invalid_input"},
		{name: "read_events", method: "GET", path: sessionPath("ses", "/events"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, _ := field(res, "events")
			array, ok := items.([]any)
			if !ok || len(array) != 2 {
				t.Errorf("two events expected, got %v", items)
			}
			expectField(t, res, "events.1.seq", float64(2))
		}},
		{name: "grep", method: "GET", path: sessionPath("ses", "/grep?q=needle"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			items, _ := field(res, "items")
			array, ok := items.([]any)
			if !ok || len(array) != 1 {
				t.Errorf("one match expected, got %v", items)
				return
			}
			item, _ := array[0].(map[string]any)
			excerpt, _ := item["excerpt"].(string)
			if !strings.Contains(excerpt, "needle") {
				t.Errorf("match excerpt does not contain needle: %q", excerpt)
			}
		}},
		{name: "grep_no_match", method: "GET", path: sessionPath("ses", "/grep?q=absentword"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "items", []any{})
		}},
		{name: "send_first", method: "POST", path: sessionPath("ses", "/send"), body: sendBody("idem-1", "first request", "seq"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			if _, ok := field(res, "status"); !ok {
				t.Errorf("turn status missing in %s", trimBody(res.body))
			}
			capture(t, s, res, "turn", "id")
		}},
		{name: "send_duplicate_same_payload", method: "POST", path: sessionPath("ses", "/send"), body: sendBody("idem-1", "first request", "seq"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "id", s.id("turn"))
		}},
		{name: "send_duplicate_different_payload", method: "POST", path: sessionPath("ses", "/send"), body: sendBody("idem-1", "different request", "seq"), wantStatus: 409, wantCode: "conflict"},
		{name: "append_after_send_is_stale", method: "POST", path: sessionPath("ses", "/append"), body: func(s *session) string {
			return requestBody(map[string]any{"expected_seq": 2, "kind": "note", "content": "late"})
		}, wantStatus: 409, wantCode: "stale"},
		{name: "archive", method: "POST", path: sessionPath("ses", "/archive"), body: bodyOf("{}"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "state", "archived")
		}},
		{name: "append_after_archive", method: "POST", path: sessionPath("ses", "/append"), body: func(s *session) string {
			return requestBody(map[string]any{"expected_seq": s.number("seq"), "kind": "note", "content": "sealed"})
		}, wantStatus: 409, wantCode: "archived"},
		{name: "send_after_archive", method: "POST", path: sessionPath("ses", "/send"), body: sendBody("idem-after-archive", "sealed", "seq"), wantStatus: 409, wantCode: "archived"},
	}
	runScenario(t, "session_lifecycle", rawA, rawB, steps)
}
