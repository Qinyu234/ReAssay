package modelserver_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reassay/llm"
	"reassay/modelserver"
	"testing"
)

func waitForVendor(r *http.Request, block <-chan struct{}) bool {
	if block == nil {
		return true
	}
	select {
	case <-block:
		return true
	case <-r.Context().Done():
		return false
	}
}
func writeVendorStream(w http.ResponseWriter, text string, tool *modelserver.ToolCall) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if tool != nil {
		sendVendorEvent(w, flusher, vendorToolPayload(tool))
	}
	runes := []rune(text)
	half := len(runes) / 2
	sendVendorEvent(w, flusher, vendorTextPayload(string(runes[:half])))
	sendVendorEvent(w, flusher, vendorTextPayload(string(runes[half:])))
	sendVendorEvent(w, flusher, vendorUsagePayload())
	fmt.Fprint(w, "data: [DONE]\n\n")
}
func sendVendorEvent(w http.ResponseWriter, flusher http.Flusher, payload any) {
	raw, _ := json.Marshal(payload)
	fmt.Fprintf(w, "data: %s\n\n", raw)
	if flusher != nil {
		flusher.Flush()
	}
}
func vendorToolPayload(tool *modelserver.ToolCall) any {
	return map[string]any{"model": "fake-1",
		"choices": []any{map[string]any{"delta": map[string]any{"tool_calls": []any{map[string]any{"index": 0,
			"id": tool.ID, "type": "function", "function": map[string]any{"name": tool.Name, "arguments": tool.Arguments}}}}}}}
}
func vendorTextPayload(text string) any {
	return map[string]any{"model": "fake-1", "choices": []any{map[string]any{"delta": map[string]any{"content": text}}}}
}
func vendorUsagePayload() any {
	return map[string]any{"model": "fake-1", "choices": []any{},
		"usage": map[string]any{"prompt_tokens": 10, "completion_tokens": 5,
			"completion_tokens_details": map[string]any{"reasoning_tokens": 2}}}
}
func writeVendorJSON(w http.ResponseWriter, text string, tool *modelserver.ToolCall) {
	message := map[string]any{"role": "assistant", "content": text}
	if tool != nil {
		message["tool_calls"] = []any{map[string]any{"id": tool.ID,
			"type": "function", "function": map[string]any{"name": tool.Name, "arguments": tool.Arguments}}}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"model": "fake-1",
		"choices": []any{map[string]any{"message": message}}, "usage": vendorUsagePayload().(map[string]any)["usage"]})
}
func newServer(t *testing.T, seats int) (*modelserver.Server, *fakeVendor, *httptest.Server) {
	t.Helper()
	vendor := newFakeVendor(t)
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{Root: root,
		ConfigurationsPath: filepath.Join(root, "configurations.json"),
		Client: &llm.Client{HTTP: vendor.srv.Client(), Key: func(string) (string, error) {
			return "test-key", nil
		}}, Seats: seats})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	front := httptest.NewServer(server.Handler())
	t.Cleanup(func() {
		_ = server.Close()
	})
	t.Cleanup(front.Close)
	return server, vendor, front
}
func chatBody(id, provider, text string, stream bool) string {
	payload := map[string]any{"id": id, "provider": provider,
		"model": "fake-1", "messages": []any{map[string]any{"role": "user", "text": text}}}
	if stream {
		payload["stream"] = true
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}
