package provider_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/reassay/reassay/internal/preset"
	"github.com/reassay/reassay/internal/provider"
)

func TestOllamaRealWireShapeAndPinnedTools(t *testing.T) {
	var body []byte
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("path=%s", r.URL.Path)
		}
		authorization = r.Header.Get("Authorization")
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model":"qwen3.5:4b","done":true,"message":{"role":"assistant","content":"ok","tool_calls":[{"function":{"name":"Read","arguments":{"path":"a.txt"}}}]},"prompt_eval_count":3,"eval_count":1}`)
	}))
	defer server.Close()
	endpoint := provider.Endpoint{EndpointID: "ollama-local", WireProtocol: "custom_adapter", BaseURL: server.URL, DataTier: "local_only", Enabled: true}
	spec := provider.ModelSpec{Provider: provider.ProviderOllama, EndpointID: "ollama-local", ModelID: "qwen3.5:4b"}
	prepared, err := provider.PrepareOllama(endpoint, spec, "system", []provider.Message{{Role: "user", Content: "hi"}}, preset.ToolDefs())
	if err != nil {
		t.Fatal(err)
	}
	if len(prepared.PayloadSHA256) != 64 {
		t.Fatalf("payload sha=%q", prepared.PayloadSHA256)
	}
	response, err := prepared.Chat(context.Background(), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if response.Content != "ok" || len(response.ToolCalls) != 1 || response.ToolCalls[0].Function.Name != "Read" {
		t.Fatalf("response=%+v", response)
	}
	var args map[string]any
	if err := json.Unmarshal(response.ToolCalls[0].Function.Arguments, &args); err != nil || args["path"] != "a.txt" {
		t.Fatalf("args=%s err=%v", args, err)
	}
	if authorization != "" {
		t.Fatalf("credential sent: %q", authorization)
	}
	var request struct {
		Model    string             `json:"model"`
		Stream   bool               `json:"stream"`
		Think    bool               `json:"think"`
		Tools    []provider.Tool    `json:"tools"`
		Messages []provider.Message `json:"messages"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatal(err)
	}
	if request.Model != "qwen3.5:4b" || request.Stream || request.Think {
		t.Fatalf("request=%s", body)
	}
	if len(request.Tools) != 6 || len(request.Messages) != 2 || request.Messages[0].Content != "system" {
		t.Fatalf("request=%s", body)
	}
	for _, name := range preset.Names() {
		found := false
		for _, tool := range request.Tools {
			if tool.Function.Name == name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing tool %s in %s", name, body)
		}
	}
}

func TestOllamaRejectsExternalAndCredentialedEndpoints(t *testing.T) {
	spec := provider.ModelSpec{Provider: provider.ProviderOllama, EndpointID: "ollama-local", ModelID: "qwen3.5:4b"}
	for _, base := range []string{"https://example.com", "http://127.0.0.1:11434?token=x", "http://user:pass@127.0.0.1:11434"} {
		endpoint := provider.Endpoint{EndpointID: "ollama-local", WireProtocol: "custom_adapter", BaseURL: base, DataTier: "local_only", Enabled: true}
		if _, err := provider.PrepareOllama(endpoint, spec, "", nil, nil); err == nil {
			t.Fatalf("accepted %s", base)
		}
	}
}

func TestCanonicalJSONSortsAndDoesNotEscapeHTML(t *testing.T) {
	got, err := provider.CanonicalJSON([]byte(`{"z":1,"a":"<&>","n":1e0}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":"<&>","n":1,"z":1}` {
		t.Fatalf("got=%s", got)
	}
	if !strings.Contains(string(got), "<&>") {
		t.Fatalf("got=%s", got)
	}
}
