package modeld_test

// Client 的测试：真 modeld + 假厂商（本地 httptest，说 openai-chat 协议）。
//
// 不碰真模型、不联网：这里验的是「请求怎么发、回执怎么接、错误怎么出来」，
// 与模型答得好不好无关。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"reassay/llm"
	"reassay/modeld"
)

// clientVendor 是最小可编程的 openai-chat 厂商。Client 只发非流式请求，
// 所以这里只实现 JSON 回应。
type clientVendor struct {
	srv  *httptest.Server
	mu   sync.Mutex
	hits int
	text string
	tool *modeld.ToolCall
}

func newClientVendor(t *testing.T) *clientVendor {
	t.Helper()
	v := &clientVendor{text: "这一轮做完了。"}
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

// newModeld 起一个 in-process modeld，返回它的 HTTP 前端、令牌和假厂商。
func newModeld(t *testing.T) (*httptest.Server, string, *clientVendor) {
	t.Helper()
	vendor := newClientVendor(t)
	server, err := modeld.New(modeld.Config{
		Root: t.TempDir(),
		Client: &llm.Client{
			HTTP: vendor.srv.Client(),
			Key:  func(string) (string, error) { return "test-key", nil },
		},
	})
	if err != nil {
		t.Fatalf("起 modeld：%v", err)
	}
	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)
	return front, server.Token(), vendor
}

func TestClientChatAgainstModeld(t *testing.T) {
	front, token, vendor := newModeld(t)
	client := &modeld.Client{BaseURL: front.URL, Token: token, HTTP: front.Client()}

	reply, err := client.Chat(context.Background(), modeld.ChatRequest{
		ID:       modeld.NewRequestID(),
		Provider: vendor.srv.URL,
		Model:    "fake-1",
		System:   "你在一个可逆的世界里工作。",
		Messages: []modeld.Message{{Role: "user", Text: "把 a.txt 改对"}},
		Tools: []modeld.Tool{{
			Name: "bash", Description: "run", Parameters: json.RawMessage(`{"type":"object"}`),
		}},
	})
	if err != nil {
		t.Fatalf("调用失败：%v", err)
	}
	if reply.Text != "这一轮做完了。" {
		t.Fatalf("文本 = %q", reply.Text)
	}
	if reply.Usage.Input != 10 || reply.Usage.Output != 5 {
		t.Fatalf("用量 = %+v，期望 input=10 output=5", reply.Usage)
	}
	if reply.Replayed {
		t.Fatal("第一次调用不该是回放")
	}
	vendor.mu.Lock()
	hits := vendor.hits
	vendor.mu.Unlock()
	if hits != 1 {
		t.Fatalf("厂商收到 %d 次，期望 1 次", hits)
	}
}

// 工具调用要原样接回来：id / name / arguments 一个都不能改。
func TestClientChatReturnsToolCalls(t *testing.T) {
	front, token, vendor := newModeld(t)
	vendor.mu.Lock()
	vendor.tool = &modeld.ToolCall{
		ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`,
	}
	vendor.mu.Unlock()

	client := &modeld.Client{BaseURL: front.URL, Token: token, HTTP: front.Client()}
	reply, err := client.Chat(context.Background(), modeld.ChatRequest{
		ID: modeld.NewRequestID(), Provider: vendor.srv.URL, Model: "fake-1",
		Messages: []modeld.Message{{Role: "user", Text: "改吧"}},
	})
	if err != nil {
		t.Fatalf("调用失败：%v", err)
	}
	if len(reply.ToolCalls) != 1 {
		t.Fatalf("工具调用 %d 个，期望 1 个", len(reply.ToolCalls))
	}
	call := reply.ToolCalls[0]
	if call.ID != "call-01" || call.Name != "bash" || call.Arguments != `{"command":"echo two > a.txt"}` {
		t.Fatalf("工具调用 = %+v", call)
	}
}

// 没有 id 在本地就拒绝：不能把一次身份不明的调用发出去。
func TestClientRequiresID(t *testing.T) {
	client := &modeld.Client{BaseURL: "http://127.0.0.1:1", HTTP: http.DefaultClient}
	if _, err := client.Chat(context.Background(), modeld.ChatRequest{Provider: "x", Model: "y"}); err == nil {
		t.Fatal("缺 id 应该报错")
	} else if !strings.Contains(err.Error(), "id") {
		t.Fatalf("错误没说清缺 id：%v", err)
	}
}

// 非 2xx 要带状态和正文里的 error 字段，且不能返回半份回执。
func TestClientErrorCarriesStatusAndErrorField(t *testing.T) {
	long := strings.Repeat("坏", 500)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "模型服务挂了：" + long})
	}))
	t.Cleanup(server.Close)

	client := &modeld.Client{BaseURL: server.URL, HTTP: server.Client()}
	reply, err := client.Chat(context.Background(), modeld.ChatRequest{
		ID: modeld.NewRequestID(), Provider: "x", Model: "y",
		Messages: []modeld.Message{{Role: "user", Text: "hi"}},
	})
	if err == nil {
		t.Fatal("502 应该报错")
	}
	if reply != nil {
		t.Fatalf("出错时不该返回半份回执：%+v", reply)
	}
	message := err.Error()
	if !strings.Contains(message, "502") {
		t.Fatalf("错误里没有状态码：%s", message)
	}
	if !strings.Contains(message, "模型服务挂了") {
		t.Fatalf("错误里没有 error 字段：%s", message)
	}
	if !strings.Contains(message, "…") {
		t.Fatalf("长错误没截断：%s", message)
	}
}

// NewRequestID 是幂等键：长度固定，连续生成不撞。
func TestNewRequestIDIsUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		id := modeld.NewRequestID()
		if len(id) != 32 {
			t.Fatalf("id 长度 = %d，期望 32：%q", len(id), id)
		}
		if seen[id] {
			t.Fatalf("id 撞了：%s", id)
		}
		seen[id] = true
	}
}
