package modelserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reassay/llm"
	"reassay/modelserver"
	"sync"
	"testing"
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
		message["tool_calls"] = []any{map[string]any{"id": tool.ID,
			"type": "function", "function": map[string]any{"name": tool.Name, "arguments": tool.Arguments}}}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"model": "fake-1",
		"choices": []any{map[string]any{"message": message}},
		"usage":   map[string]any{"prompt_tokens": 10, "completion_tokens": 5}})
}
func newModelServer(t *testing.T) (*httptest.Server, string, *clientVendor) {
	t.Helper()
	vendor := newClientVendor(t)
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{Root: root,
		ConfigurationsPath: filepath.Join(root, "configurations.json"),
		Client: &llm.Client{HTTP: vendor.srv.Client(), Key: func(string) (string, error) {
			return "test-key", nil
		}}})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	front := httptest.NewServer(server.Handler())
	t.Cleanup(func() {
		_ = server.Close()
	})
	t.Cleanup(front.Close)
	return front, server.Token(), vendor
}
func TestClientChatAgainstModelServer(t *testing.T) {
	__ractx := &_rac2a03279Ctx{v0: t}
	defer func() {
		value := recover()
		_rac2a03279RecoverReturn(value)
	}()
	defer func() {
		_rac2a03279RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac2a03279Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     string
	v3     *clientVendor
	v4     *modelserver.Client
	v5     *modelserver.ChatResponse
	v6     error
	v7     int
	defers []func()
}

func (__ractx *_rac2a03279Ctx) _rac2a03279Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newModelServer(__ractx.v0)
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step2() {
	__ractx.v4 = &modelserver.Client{BaseURL: __ractx.v1.URL, Token: __ractx.v2, HTTP: __ractx.v1.Client()}
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Step3() {
	__ractx.v5, __ractx.v6 = __ractx.v4.Chat(context.Background(),
		modelserver.ChatRequest{ID: modelserver.NewRequestID(),
			Provider: __ractx.v3.srv.URL, Model: "fake-1",
			System:   "You work in a reversible world.",
			Messages: []modelserver.Message{{Role: "user", Text: "fix a.txt"}},
			Tools:    []modelserver.Tool{{Name: "bash", Description: "run", Parameters: json.RawMessage(`{"type":"object"}`)}}})
}
func (__ractx *_rac2a03279Ctx) _rac2a03279Cond5() bool {
	return __ractx.v6 != nil
}
