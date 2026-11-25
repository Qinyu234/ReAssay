package modelserver_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"reassay/modelserver"
)

func getJSON(t *testing.T, front *httptest.Server, token, path string) (*http.Response, []byte) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, front.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, raw
}

func createTestSession(t *testing.T, front *httptest.Server, token, provider string) modelserver.SessionSummary {
	t.Helper()
	response, raw := postJSON(t, front, token, "/v1/sessions", map[string]any{
		"cwd": "/work/project", "provider": provider, "model": "fake-1",
	})
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status %d: %s", response.StatusCode, raw)
	}
	var summary modelserver.SessionSummary
	if err := json.Unmarshal(raw, &summary); err != nil {
		t.Fatal(err)
	}
	return summary
}

func TestSessionSixPrimitiveFlow(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	token := server.Token()
	summary := createTestSession(t, front, token, vendor.URL())

	response, raw := postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/append", map[string]any{
		"events": []any{map[string]any{"type": "message", "dir": "out", "role": "user", "content": "inspect the scheduler"}},
	})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("append status %d: %s", response.StatusCode, raw)
	}

	sendBody := map[string]any{"id": "send-1", "system": "You are a careful engineer.", "prompt": "continue"}
	response, raw = postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/send", sendBody)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("send status %d: %s", response.StatusCode, raw)
	}
	var reply modelserver.ChatResponse
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Text != "done for this round." || vendor.Hits() != 1 {
		t.Fatalf("reply = %+v hits = %d", reply, vendor.Hits())
	}

	response, raw = postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/send", sendBody)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("replay status %d: %s", response.StatusCode, raw)
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatal(err)
	}
	if !reply.Replayed || vendor.Hits() != 1 {
		t.Fatalf("replay = %+v hits = %d", reply, vendor.Hits())
	}

	response, raw = getJSON(t, front, token, "/v1/sessions/"+summary.ID)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("read status %d: %s", response.StatusCode, raw)
	}
	var view modelserver.SessionView
	if err := json.Unmarshal(raw, &view); err != nil {
		t.Fatal(err)
	}
	if len(view.Records) != 4 {
		t.Fatalf("records = %d: %+v", len(view.Records), view.Records)
	}
	assistants := 0
	contexts := 0
	for _, event := range view.Records {
		if event.Role == "assistant" {
			assistants++
		}
		if event.Type == "context" {
			contexts++
			if len(event.PrefixDigest) != 64 {
				t.Fatalf("prefix digest = %q", event.PrefixDigest)
			}
		}
	}
	if assistants != 1 || contexts != 1 {
		t.Fatalf("assistants = %d contexts = %d", assistants, contexts)
	}

	response, raw = getJSON(t, front, token, "/v1/sessions/search?q="+url.QueryEscape("scheduler"))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("search status %d: %s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), summary.ID) {
		t.Fatalf("search missing session: %s", raw)
	}

	response, raw = postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/kill", map[string]any{"reason": "done"})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("kill status %d: %s", response.StatusCode, raw)
	}
	response, raw = postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/append", map[string]any{
		"events": []any{map[string]any{"type": "message", "role": "user", "content": "too late"}},
	})
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("append after kill status %d: %s", response.StatusCode, raw)
	}
}

func TestSessionRejectsPrefixChangeAndPromptIDReuse(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	token := server.Token()
	summary := createTestSession(t, front, token, vendor.URL())

	body := map[string]any{"id": "send-1", "system": "prefix one", "prompt": "first"}
	response, raw := postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/send", body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("first send status %d: %s", response.StatusCode, raw)
	}
	body["system"] = "prefix two"
	response, raw = postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/send", body)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("prefix change status %d: %s", response.StatusCode, raw)
	}
	body["system"] = "prefix one"
	body["prompt"] = "different"
	response, raw = postJSON(t, front, token, "/v1/sessions/"+summary.ID+"/send", body)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("prompt reuse status %d: %s", response.StatusCode, raw)
	}
	if vendor.Hits() != 1 {
		t.Fatalf("vendor hits = %d", vendor.Hits())
	}
}
