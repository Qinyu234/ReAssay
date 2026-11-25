package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"reassay/store"
)

type sessionReply struct {
	ID        string        `json:"id"`
	Project   string        `json:"project"`
	Cwd       string        `json:"cwd"`
	Provider  string        `json:"provider"`
	Model     string        `json:"model"`
	CreatedAt int64         `json:"created_at"`
	Events    []store.Event `json:"events"`
}

type sessionListReply struct {
	Sessions []struct {
		ID        string `json:"id"`
		Project   string `json:"project"`
		Cwd       string `json:"cwd"`
		Provider  string `json:"provider"`
		Model     string `json:"model"`
		CreatedAt int64  `json:"created_at"`
		Events    int    `json:"events"`
	} `json:"sessions"`
}

func TestSessionLifecycle(t *testing.T) {
	f := newFixture(t)

	if response, _ := f.do(t, http.MethodGet, "/v1/sessions", "", nil); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("list sessions without a token: status code %d, want 401", response.StatusCode)
	}
	createBody := `{"cwd":` + quoteJSON(f.root) + `,"provider":"p","model":"m"}`
	if response, _ := f.do(t, http.MethodPost, "/v1/sessions", "", strings.NewReader(createBody)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("create a session without a token: status code %d, want 401", response.StatusCode)
	}

	response, raw := f.do(t, http.MethodPost, "/v1/sessions", f.server.Token(), strings.NewReader(createBody))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create session: status code %d: %s", response.StatusCode, raw)
	}
	var created sessionReply
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("cannot decode the create-session response: %v", err)
	}
	if created.ID == "" || created.Cwd != f.root || created.Provider != "p" || created.Model != "m" {
		t.Fatalf("created session = %+v", created)
	}
	if created.CreatedAt == 0 {
		t.Fatalf("created_at is not set: %+v", created)
	}
	if created.Events == nil || len(created.Events) != 0 {
		t.Fatalf("a new session should have an empty events array: %+v", created.Events)
	}

	response, raw = f.do(t, http.MethodGet, "/v1/sessions", f.server.Token(), nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("list sessions: status code %d: %s", response.StatusCode, raw)
	}
	var list sessionListReply
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("cannot decode the session list: %v", err)
	}
	found := false
	for _, item := range list.Sessions {
		if item.ID == created.ID {
			found = true
			if item.Events != 0 {
				t.Fatalf("new session event count = %d, want 0", item.Events)
			}
		}
		if item.ID == f.session.ID() && item.Events != 1 {
			t.Fatalf("sample session event count = %d, want 1", item.Events)
		}
	}
	if !found {
		t.Fatalf("the freshly created session is missing from the list: %+v", list.Sessions)
	}

	response, raw = f.do(t, http.MethodGet, "/v1/sessions/"+created.ID, f.server.Token(), nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("get session: status code %d: %s", response.StatusCode, raw)
	}
	var got sessionReply
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the session: %v", err)
	}
	if got.ID != created.ID || got.Provider != "p" {
		t.Fatalf("fetched session = %+v", got)
	}

	if response, _ := f.do(t, http.MethodGet, "/v1/sessions/no-such", f.server.Token(), nil); response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing session: status code %d, want 404", response.StatusCode)
	}

	appendBody := `{"type":"message","role":"user","content":"add one"}`
	response, raw = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(appendBody))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("append: status code %d: %s", response.StatusCode, raw)
	}
	var appended store.Event
	if err := json.Unmarshal(raw, &appended); err != nil {
		t.Fatalf("cannot decode the append response: %v", err)
	}
	if appended.Seq != 0 || appended.Time == 0 || appended.Content != "add one" {
		t.Fatalf("event after append = %+v", appended)
	}

	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(`{"seq":9,"type":"message"}`))
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("append with seq: status code %d, want 400", response.StatusCode)
	}
	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(`{"type":"kill"}`))
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("append kill: status code %d, want 400", response.StatusCode)
	}

	response, raw = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/kill", f.server.Token(), strings.NewReader(`{"reason":"finished testing"}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("kill: status code %d: %s", response.StatusCode, raw)
	}
	var killed struct {
		Session string `json:"session"`
		Killed  bool   `json:"killed"`
		Reason  string `json:"reason"`
	}
	if err := json.Unmarshal(raw, &killed); err != nil {
		t.Fatalf("cannot decode the kill response: %v", err)
	}
	if killed.Session != created.ID || !killed.Killed || killed.Reason != "finished testing" {
		t.Fatalf("kill response = %+v", killed)
	}

	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/kill", f.server.Token(), strings.NewReader(`{"reason":"try again"}`))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("second kill: status code %d, want 409", response.StatusCode)
	}
	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(`{"type":"message","content":"add after death"}`))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("append after kill: status code %d, want 409", response.StatusCode)
	}
}

func TestSendAfterKillIs409(t *testing.T) {
	fake := newFakeModel(t)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/kill", f.server.Token(), strings.NewReader(`{"reason":"stop"}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("kill: status code %d: %s", response.StatusCode, raw)
	}
	before := len(f.files(t).Events)

	response, raw = f.send(t, f.session.ID(), sendBody("more to do", 0))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("send after kill: status code %d, want 409: %s", response.StatusCode, raw)
	}
	after := len(f.files(t).Events)
	if after != before {
		t.Fatalf("send after kill wrote events: %d -> %d", before, after)
	}
	if requests := fake.requests(); len(requests) != 0 {
		t.Fatalf("send after kill hit the model %d times", len(requests))
	}
}

func quoteJSON(value string) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
