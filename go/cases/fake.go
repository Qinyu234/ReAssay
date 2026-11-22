package cases

// 假厂商：一个本地 HTTP 服务，说 openai-chat 的流式协议，按剧本一句一句
// 吐工具调用。它只替换「模型决定下一步」。别的都是真的：请求编码、SSE 解帧、
// agent 循环、工具执行、记账、会话。
//
// 为什么不用真模型：这一套要回答的是「内部机制撑不撑得住」，不是「模型写得
// 好不好」；而且用例必须可复现、不花钱、不联网。

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
)

// fakeVendor 按顺序吐出剧本里的工具调用，最后给一句收尾文本。
type fakeVendor struct {
	steps []Step
	srv   *httptest.Server

	mu    sync.Mutex
	turn  int      // 已经回过几次
	calls []string // 发出去的 call id，按顺序
}

// newFakeVendor 起一个假厂商。调用方负责 Close。
func newFakeVendor(steps []Step) *fakeVendor {
	f := &fakeVendor{steps: steps}
	f.srv = httptest.NewServer(http.HandlerFunc(f.handle))
	return f
}

func (f *fakeVendor) Close() { f.srv.Close() }

// URL 直接当 Provider 用：llm 认 http(s) 地址，wire 按 openai-chat。
func (f *fakeVendor) URL() string { return f.srv.URL }

// Calls 是已经发出去的工具调用 id。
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
		// 收尾：一段不带工具调用的文本，agent 循环看到它就停。
		send(map[string]any{
			"model":   "fake",
			"choices": []any{map[string]any{"delta": map[string]any{"content": "这一轮做完了。"}}},
		})
		fmt.Fprint(w, "data: [DONE]\n\n")
		return
	}

	args, err := stepArguments(*step)
	if err != nil {
		// 剧本写坏了：把这个错当成模型的一次失败调用，让用例在断言里炸出来。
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

// stepArguments 把剧本里的一步翻成工具参数 JSON。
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
