package modelserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"reassay/llm"
	"reassay/modelserver"
	"reassay/telemetry"
)

type clientVendor struct {
	srv  *httptest.Server
	mu   sync.Mutex
	hits int
	text string
	tool *modelserver.ToolCall
}

func newClientVendor(t *testing.T) *clientVendor {
	t.Helper()
	v := &clientVendor{text: "done for this round."}
	v.srv = httptest.NewServer(http.HandlerFunc(v.handle))
	t.Cleanup(v.srv.Close)
	return v
}

func (v *clientVendor) handle(w http.ResponseWriter, r *http.Request) {
	v.mu.Lock()
	v.hits++
	text, tool := v.text, v.tool
	v.mu.Unlock()

	message := map[string]any{"role": "assistant", "content": text}
	if tool != nil {
		message["tool_calls"] = []any{map[string]any{
			"id": tool.ID, "type": "function",
			"function": map[string]any{"name": tool.Name, "arguments": tool.Arguments},
		}}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"model":   "fake-1",
		"choices": []any{map[string]any{"message": message}},
		"usage":   map[string]any{"prompt_tokens": 10, "completion_tokens": 5},
	})
}

func newModelServer(t *testing.T) (*httptest.Server, string, *clientVendor) {
	t.Helper()
	vendor := newClientVendor(t)
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{
		Root:               root,
		ConfigurationsPath: filepath.Join(root, "configurations.json"),
		Client: &llm.Client{
			HTTP: vendor.srv.Client(),
			Key:  func(string) (string, error) { return "test-key", nil },
		},
	})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	front := httptest.NewServer(server.Handler())
	t.Cleanup(func() { _ = server.Close() })
	t.Cleanup(front.Close)
	return front, server.Token(), vendor
}

func TestClientChatAgainstModelServer(t *testing.T) {
	front, token, vendor := newModelServer(t)
	client := &modelserver.Client{BaseURL: front.URL, Token: token, HTTP: front.Client()}

	reply, err := client.Chat(context.Background(), modelserver.ChatRequest{
		ID:       modelserver.NewRequestID(),
		Provider: vendor.srv.URL,
		Model:    "fake-1",
		System:   "You work in a reversible world.",
		Messages: []modelserver.Message{{Role: "user", Text: "fix a.txt"}},
		Tools: []modelserver.Tool{{
			Name: "bash", Description: "run", Parameters: json.RawMessage(`{"type":"object"}`),
		}},
	})
	if err != nil {
		t.Fatalf("call failed: %v", err)
	}
	if reply.Text != "done for this round." {
		t.Fatalf("text = %q", reply.Text)
	}
	if reply.Usage.Input != 10 || reply.Usage.Output != 5 {
		t.Fatalf("usage = %+v, want input=10 output=5", reply.Usage)
	}
	if reply.Replayed {
		t.Fatal("the first call should not be a replay")
	}
	vendor.mu.Lock()
	hits := vendor.hits
	vendor.mu.Unlock()
	if hits != 1 {
		t.Fatalf("vendor received %d requests, want 1", hits)
	}
}

func TestClientChatReturnsToolCalls(t *testing.T) {
	front, token, vendor := newModelServer(t)
	vendor.mu.Lock()
	vendor.tool = &modelserver.ToolCall{
		ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`,
	}
	vendor.mu.Unlock()

	client := &modelserver.Client{BaseURL: front.URL, Token: token, HTTP: front.Client()}
	reply, err := client.Chat(context.Background(), modelserver.ChatRequest{
		ID: modelserver.NewRequestID(), Provider: vendor.srv.URL, Model: "fake-1",
		Messages: []modelserver.Message{{Role: "user", Text: "go ahead"}},
	})
	if err != nil {
		t.Fatalf("call failed: %v", err)
	}
	if len(reply.ToolCalls) != 1 {
		t.Fatalf("tool call count %d, want 1", len(reply.ToolCalls))
	}
	call := reply.ToolCalls[0]
	if call.ID != "call-01" || call.Name != "bash" || call.Arguments != `{"command":"echo two > a.txt"}` {
		t.Fatalf("tool call = %+v", call)
	}
}

func TestClientSendsSessionHeader(t *testing.T) {
	captured := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured <- r.Header.Get("X-ReAssay-Session")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(modelserver.ChatResponse{ID: "req", Model: "fake-1"})
	}))
	t.Cleanup(server.Close)

	recorder, err := telemetry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open telemetry: %v", err)
	}
	t.Cleanup(func() { _ = recorder.Close() })
	ctx, span := recorder.Start(context.Background(), "session.send", trace.SpanKindServer,
		attribute.String("session.id", "sess-client"),
	)
	defer span.End()

	client := &modelserver.Client{BaseURL: server.URL, HTTP: server.Client()}
	if _, err := client.Chat(ctx, modelserver.ChatRequest{
		ID: modelserver.NewRequestID(), Provider: "x", Model: "y",
		Messages: []modelserver.Message{{Role: "user", Text: "hi"}},
	}); err != nil {
		t.Fatalf("call failed: %v", err)
	}
	select {
	case got := <-captured:
		if got != "sess-client" {
			t.Fatalf("X-ReAssay-Session = %q, want sess-client", got)
		}
	default:
		t.Fatal("the server did not receive X-ReAssay-Session")
	}
}

func TestClientRequiresID(t *testing.T) {
	client := &modelserver.Client{BaseURL: "http://127.0.0.1:1", HTTP: http.DefaultClient}
	if _, err := client.Chat(context.Background(), modelserver.ChatRequest{Provider: "x", Model: "y"}); err == nil {
		t.Fatal("missing id should report an error")
	} else if !strings.Contains(err.Error(), "id") {
		t.Fatalf("the error does not explain that id is missing: %v", err)
	}
}

func TestClientErrorCarriesStatusAndErrorField(t *testing.T) {
	long := strings.Repeat("x", 500)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "model service is down: " + long})
	}))
	t.Cleanup(server.Close)

	client := &modelserver.Client{BaseURL: server.URL, HTTP: server.Client()}
	reply, err := client.Chat(context.Background(), modelserver.ChatRequest{
		ID: modelserver.NewRequestID(), Provider: "x", Model: "y",
		Messages: []modelserver.Message{{Role: "user", Text: "hi"}},
	})
	if err == nil {
		t.Fatal("502 should report an error")
	}
	if reply != nil {
		t.Fatalf("no partial receipt should be returned on error: %+v", reply)
	}
	message := err.Error()
	if !strings.Contains(message, "502") {
		t.Fatalf("the error does not contain the status code: %s", message)
	}
	if !strings.Contains(message, "model service is down") {
		t.Fatalf("the error does not contain the error field: %s", message)
	}
	if !strings.Contains(message, "…") {
		t.Fatalf("the long error was not truncated: %s", message)
	}
}

func TestNewRequestIDIsUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		id := modelserver.NewRequestID()
		if len(id) != 32 {
			t.Fatalf("id length = %d, want 32: %q", len(id), id)
		}
		if seen[id] {
			t.Fatalf("id collision: %s", id)
		}
		seen[id] = true
	}
}
