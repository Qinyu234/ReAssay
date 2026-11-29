package fuzz

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"

	tapeB "reassay/internal/alt/kernel/tape"
	tapeA "reassay/internal/kernel/tape"
)

func FuzzSessionEventPayloadJSON(f *testing.F) {
	seeds := []string{
		`{"id":"evt_00000000000000000000000000000000","session_id":"ses_00000000000000000000000000000000","seq":1,"kind":"note","timestamp":{"wall_ms":1,"counter":0,"node":"node"},"payload":{"id":"evt_00000000000000000000000000000000","seq":1,"content":"hello"}}`,
		`{"id":"evt_bad","seq":-1,"payload":{"content":"x"}}`,
		`{"payload":{"content":"é🙂","arguments":"{\"source\":\"cat x\"}"}}`,
		`{"timestamp":{"wall_ms":0,"counter":0}}`,
		`{"payload":null}`, `{}`, `null`, `[]`, `{`, `{"payload":{"content":"x"}} {}`,
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 16<<10 {
			return
		}
		var eventA tapeA.Event
		var eventB tapeB.Event
		var turnA tapeA.Turn
		var turnB tapeB.Turn
		var failureA tapeA.Failure
		var failureB tapeB.Failure
		if err := json.Unmarshal(data, &eventA); err == nil {
			if len(eventA.Payload) > 0 && !json.Valid(eventA.Payload) {
				t.Fatalf("A event contains invalid payload JSON")
			}
			_, _ = json.Marshal(eventA)
		}
		if err := json.Unmarshal(data, &eventB); err == nil {
			if len(eventB.Payload) > 0 && !json.Valid(eventB.Payload) {
				t.Fatalf("B event contains invalid payload JSON")
			}
			_, _ = json.Marshal(eventB)
		}
		_ = json.Unmarshal(data, &turnA)
		_ = json.Unmarshal(data, &turnB)
		_ = json.Unmarshal(data, &failureA)
		_ = json.Unmarshal(data, &failureB)
	})
}

func TestSessionEventPayloadJSONTable(t *testing.T) {
	cases := []struct {
		body  string
		valid bool
	}{
		{`{"id":"evt_00000000000000000000000000000000","session_id":"ses_00000000000000000000000000000000","seq":1,"kind":"note","timestamp":{"wall_ms":1,"counter":0,"node":"node"},"payload":{"content":"hello"}}`, true},
		{`{"payload":{"content":"é🙂"}}`, true},
		{`{"payload":null}`, true},
		{`{"timestamp":{"wall_ms":0,"counter":0}}`, false},
		{`{"timestamp":{"wall_ms":-1,"counter":0,"node":"node"}}`, false},
		{`{"payload":{"content":"x"}} {}`, false},
		{`{`, false},
	}
	for index, test := range cases {
		t.Run(string(rune('a'+index)), func(t *testing.T) {
			var eventA tapeA.Event
			var eventB tapeB.Event
			errA := json.Unmarshal([]byte(test.body), &eventA)
			errB := json.Unmarshal([]byte(test.body), &eventB)
			if (errA == nil) != test.valid || (errB == nil) != test.valid {
				t.Fatalf("event decode A=%v B=%v want valid=%v", errA, errB, test.valid)
			}
			if test.valid {
				if len(eventA.Payload) > 0 && !json.Valid(eventA.Payload) || len(eventB.Payload) > 0 && !json.Valid(eventB.Payload) {
					t.Fatal("decoded payload is not valid JSON")
				}
			}
		})
	}
}

type sessionGrepItem struct {
	Event   fuzzEvent `json:"event"`
	Excerpt string    `json:"excerpt"`
}

func setupGrepBackend(t testing.TB, name string) (*fuzzBackend, string) {
	t.Helper()
	backend := newFuzzBackend(t, name)
	session := createFuzzSession(t, backend)
	session = appendFuzzNote(t, backend, session, strings.Repeat("é", 100)+"Needle Ω"+strings.Repeat("🙂", 100))
	session = appendFuzzNote(t, backend, session, "literal (?=x) (a+)+$ <script>alert(1)</script>")
	session = appendFuzzNote(t, backend, session, "İSTANBUL sigma Σς")
	return backend, session.ID
}

func grepSession(t testing.TB, backend *fuzzBackend, sessionID, query string) fuzzResponse {
	t.Helper()
	return backend.authorized(t, http.MethodGet, "/api/sessions/"+sessionID+"/grep?q="+url.QueryEscape(query)+"&limit=100", nil)
}

func FuzzSessionGrepExcerpt(f *testing.F) {
	backendA, sessionA := setupGrepBackend(f, "A")
	backendB, sessionB := setupGrepBackend(f, "B")
	for _, seed := range []string{"Needle", "Ω", "🙂", "(?=x)", "(a+)+$", "<script>", "istanbul", "Σ", "", strings.Repeat("a", 256), string([]byte{0xff})} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, query string) {
		if len(query) > 1024 {
			return
		}
		for _, item := range []struct {
			backend   *fuzzBackend
			sessionID string
		}{{backendA, sessionA}, {backendB, sessionB}} {
			before := item.backend.journalSize(t)
			response := grepSession(t, item.backend, item.sessionID, query)
			if response.status != http.StatusOK && response.status != http.StatusBadRequest {
				assertFuzzErrorSafe(t, item.backend, response)
				t.Fatalf("%s grep status %d", item.backend.name, response.status)
			}
			if response.status == http.StatusBadRequest {
				assertFuzzErrorSafe(t, item.backend, response)
			}
			if response.status == http.StatusOK {
				var result struct {
					Items []sessionGrepItem `json:"items"`
				}
				decodeFuzzObject(t, response, &result)
				for _, match := range result.Items {
					if match.Event.Seq == 0 || !utf8.ValidString(match.Excerpt) || utf8.RuneCountInString(match.Excerpt) > 166 {
						t.Fatalf("%s invalid excerpt %q seq=%d", item.backend.name, match.Excerpt, match.Event.Seq)
					}
				}
			}
			if after := item.backend.journalSize(t); after != before {
				t.Fatalf("%s grep mutated journal", item.backend.name)
			}
		}
	})
}

func TestSessionExcerptTable(t *testing.T) {
	cases := []struct {
		query  string
		status int
		count  int
	}{
		{"needle", http.StatusOK, 1},
		{"Ω", http.StatusOK, 1},
		{"🙂", http.StatusOK, 1},
		{"(?=x)", http.StatusOK, 1},
		{"(a+)+$", http.StatusOK, 1},
		{"<script>", http.StatusOK, 1},
		{"istanbul", http.StatusOK, 1},
		{"Σ", http.StatusOK, 1},
		{"missing", http.StatusOK, 0},
		{"", http.StatusBadRequest, 0},
		{strings.Repeat("a", 257), http.StatusBadRequest, 0},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			backend, sessionID := setupGrepBackend(t, name)
			for _, test := range cases {
				t.Run(test.query, func(t *testing.T) {
					before := backend.journalSize(t)
					response := grepSession(t, backend, sessionID, test.query)
					if response.status != test.status {
						t.Fatalf("status %d want %d: %s", response.status, test.status, response.body)
					}
					if test.status == http.StatusBadRequest {
						assertFuzzErrorSafe(t, backend, response)
						return
					}
					var result struct {
						Items []sessionGrepItem `json:"items"`
					}
					decodeFuzzObject(t, response, &result)
					if len(result.Items) != test.count {
						t.Fatalf("matches %d want %d", len(result.Items), test.count)
					}
					for _, match := range result.Items {
						if !utf8.ValidString(match.Excerpt) || utf8.RuneCountInString(match.Excerpt) > 166 {
							t.Fatalf("invalid excerpt %q", match.Excerpt)
						}
					}
					if strings.Contains(string(response.body), "<script>") {
						t.Fatal("response contains unescaped script text")
					}
					if after := backend.journalSize(t); after != before {
						t.Fatal("grep mutated session history")
					}
				})
			}
		})
	}
}
