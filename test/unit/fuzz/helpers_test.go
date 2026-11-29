package fuzz

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	apiB "reassay/internal/alt/user/api"
	apiA "reassay/internal/user/api"
)

const fuzzToken = "fuzz-local-token-0123456789"

type fuzzBackend struct {
	name     string
	root     string
	token    string
	handler  http.Handler
	close    func() error
	expected func(uint64) uint64
}

type fuzzResponse struct {
	status int
	body   []byte
	header http.Header
}

func newFuzzBackend(t testing.TB, name string) *fuzzBackend {
	t.Helper()
	t.Setenv("REASSAY_OTLP_ENDPOINT", "")
	t.Setenv("REASSAY_OTLP_AUTHORIZATION", "")
	root := t.TempDir()
	optionsA := apiA.Options{Root: root, Token: fuzzToken, Version: "fuzz", TurnRunDeadline: 2 * time.Second}
	optionsB := apiB.Options{Root: root, Token: fuzzToken, Version: "fuzz", TurnRunDeadline: 2 * time.Second}
	if name == "A" {
		server, err := apiA.New(optionsA)
		if err != nil {
			t.Fatalf("new A: %v", err)
		}
		t.Cleanup(func() {
			if err := server.Close(); err != nil {
				t.Errorf("close A: %v", err)
			}
		})
		return &fuzzBackend{name: name, root: root, token: fuzzToken, handler: server.Handler(), close: server.Close, expected: func(next uint64) uint64 {
			if next == 0 {
				return 0
			}
			return next - 1
		}}
	}
	server, err := apiB.New(optionsB)
	if err != nil {
		t.Fatalf("new B: %v", err)
	}
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close B: %v", err)
		}
	})
	return &fuzzBackend{name: name, root: root, token: fuzzToken, handler: server.Handler(), close: server.Close, expected: func(next uint64) uint64 {
		if next == 0 {
			return 0
		}
		return next - 1
	}}
}

func (b *fuzzBackend) call(t testing.TB, method, target string, body []byte, headers map[string]string) fuzzResponse {
	t.Helper()
	request := httptest.NewRequest(method, target, bytes.NewReader(body))
	request.Host = "127.0.0.1"
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	b.handler.ServeHTTP(recorder, request)
	return fuzzResponse{status: recorder.Code, body: recorder.Body.Bytes(), header: recorder.Header()}
}

func (b *fuzzBackend) authorized(t testing.TB, method, target string, body []byte) fuzzResponse {
	t.Helper()
	return b.call(t, method, target, body, map[string]string{"Authorization": "Bearer " + b.token})
}

func (b *fuzzBackend) journalSize(t testing.TB) int64 {
	t.Helper()
	info, err := os.Stat(b.root + string(os.PathSeparator) + ".reassay" + string(os.PathSeparator) + "events.jsonl")
	if err != nil {
		t.Fatalf("stat journal: %v", err)
	}
	return info.Size()
}

func mustMarshal(t testing.TB, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return data
}

func decodeFuzzObject(t testing.TB, response fuzzResponse, target any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(response.body))
	if err := decoder.Decode(target); err != nil {
		t.Fatalf("decode %s %d: %v: %s", target, response.status, err, response.body)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("trailing response value: %v", err)
	}
}

func assertFuzzErrorSafe(t testing.TB, b *fuzzBackend, response fuzzResponse) {
	t.Helper()
	if response.status >= 500 {
		t.Fatalf("%s returned %d: %s", b.name, response.status, response.body)
	}
	if strings.Contains(string(response.body), b.token) || strings.Contains(string(response.body), b.root) {
		t.Fatalf("%s leaked sensitive data: %s", b.name, response.body)
	}
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	decodeFuzzObject(t, response, &envelope)
	if envelope.Error.Code == "" || envelope.Error.Message == "" {
		t.Fatalf("%s returned malformed error: %s", b.name, response.body)
	}
}

type fuzzSession struct {
	ID      string `json:"id"`
	NextSeq uint64 `json:"next_seq"`
	State   string `json:"state"`
}

type fuzzEvent struct {
	ID        string          `json:"id"`
	SessionID string          `json:"session_id"`
	Seq       uint64          `json:"seq"`
	Kind      string          `json:"kind"`
	Payload   json.RawMessage `json:"payload"`
}

type fuzzEventView struct {
	Session fuzzSession `json:"session"`
	Events  []fuzzEvent `json:"events"`
}

func createFuzzSession(t testing.TB, b *fuzzBackend) fuzzSession {
	t.Helper()
	response := b.authorized(t, http.MethodPost, "/api/sessions", []byte(`{"title":"fuzz session"}`))
	if response.status != http.StatusCreated {
		t.Fatalf("%s create session %d: %s", b.name, response.status, response.body)
	}
	var session fuzzSession
	decodeFuzzObject(t, response, &session)
	return session
}

func readFuzzEvents(t testing.TB, b *fuzzBackend, sessionID string) fuzzEventView {
	t.Helper()
	response := b.authorized(t, http.MethodGet, "/api/sessions/"+sessionID+"/events?limit=1000", nil)
	if response.status != http.StatusOK {
		t.Fatalf("%s read events %d: %s", b.name, response.status, response.body)
	}
	var view fuzzEventView
	decodeFuzzObject(t, response, &view)
	return view
}

func appendFuzzNote(t testing.TB, b *fuzzBackend, session fuzzSession, content string) fuzzSession {
	t.Helper()
	body := mustMarshal(t, map[string]any{"expected_seq": b.expected(session.NextSeq), "kind": "note", "content": content})
	response := b.authorized(t, http.MethodPost, "/api/sessions/"+session.ID+"/append", body)
	if response.status != http.StatusOK {
		t.Fatalf("%s append %d: %s", b.name, response.status, response.body)
	}
	var event fuzzEvent
	decodeFuzzObject(t, response, &event)
	session.NextSeq = event.Seq + 1
	return session
}
