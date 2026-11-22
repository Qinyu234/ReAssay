package cases

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
)

type fakeVendor struct {
	steps []Step
	srv   *httptest.Server

	mu    sync.Mutex
	turn  int
	calls []string
}

func newFakeVendor(steps []Step) *fakeVendor {
	f := &fakeVendor{steps: steps}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

func (f *fakeVendor) Close() { f.srv.Close() }

func (f *fakeVendor) URL() string { return f.srv.URL }

func (f *fakeVendor) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeVendor) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	f.mu.Lock()
	turn := f.turn
	f.turn++
	var step *Step
	var id string
	if turn < len(f.steps) {
		step = &f.steps[turn]
		id = fmt.Sprintf("call-%02d", turn+1)
		f.calls = append(f.calls, id)
	}
	f.mu.Unlock()

	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	send := func(payload any) {
		raw, _ := json.Marshal(payload)
		fmt.Fprintf(w, "data: %s\n\n", raw)
		if flusher != nil {
			flusher.Flush()
		}
	}

	if step == nil {
		send(map[string]any{
			"model":   "fake",
			"choices": []any{map[string]any{"delta": map[string]any{"content": "这一轮做完了。"}}},
		})
		fmt.Fprint(w, "data: [DONE]\n\n")
		return
	}

	args, err := stepArguments(*step)
	if err != nil {
		send(map[string]any{"error": map[string]any{"message": err.Error()}})
		fmt.Fprint(w, "data: [DONE]\n\n")
		return
	}
	send(map[string]any{
		"model": "fake",
		"choices": []any{map[string]any{"delta": map[string]any{
			"tool_calls": []any{map[string]any{
				"index": 0,
				"id":    id,
				"type":  "function",
				"function": map[string]any{
					"name":      step.Tool,
					"arguments": args,
				},
			}},
		}}},
	})
	fmt.Fprint(w, "data: [DONE]\n\n")
}

func stepArguments(step Step) (string, error) {
	var payload any
	switch step.Tool {
	case "bash":
		payload = map[string]any{"command": step.Command}
	case "read":
		payload = map[string]any{"path": step.Path}
	case "write":
		payload = map[string]any{"path": step.Path, "content": step.Content}
	case "edit":
		payload = map[string]any{"path": step.Path, "old": step.Old, "new": step.New}
	case "todo":
		payload = map[string]any{"items": step.Items}
	default:
		return "", fmt.Errorf("用例里有不认识的工具 %q", step.Tool)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
