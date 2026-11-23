package modelserver_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"reassay/llm"
	"reassay/modelserver"
)

type fakeVendor struct {
	srv *httptest.Server

	mu            sync.Mutex
	hits          int
	concurrent    int
	maxConcurrent int
	block         chan struct{}
	failFirst     int
	text          string
	tool          *modelserver.ToolCall
	auth          string
	model         string
	traceparent   string
	maxTokens     int
	temperature   *float64
	tools         []string
}

type vendorCall struct {
	hits        int
	auth        string
	model       string
	maxTokens   int
	temperature *float64
	tools       []string
	traceparent string
}

func newFakeVendor(t *testing.T) *fakeVendor {
	t.Helper()
	v := &fakeVendor{text: "这一轮做完了。"}
	v.srv = httptest.NewServer(http.HandlerFunc(v.handle))
	t.Cleanup(v.srv.Close)
	return v
}

func (v *fakeVendor) URL() string { return v.srv.URL }

func (v *fakeVendor) Hits() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.hits
}

func (v *fakeVendor) MaxConcurrent() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.maxConcurrent
}

func (v *fakeVendor) last() vendorCall {
	v.mu.Lock()
	defer v.mu.Unlock()
	call := vendorCall{
		hits:        v.hits,
		auth:        v.auth,
		model:       v.model,
		traceparent: v.traceparent,
		maxTokens:   v.maxTokens,
		tools:       append([]string{}, v.tools...),
	}
	if v.temperature != nil {
		value := *v.temperature
		call.temperature = &value
	}
	return call
}

func (v *fakeVendor) handle(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var req struct {
		Stream      bool     `json:"stream"`
		Model       string   `json:"model"`
		MaxTokens   int      `json:"max_tokens"`
		Temperature *float64 `json:"temperature"`
		Tools       []struct {
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		} `json:"tools"`
	}
	_ = json.Unmarshal(raw, &req)

	v.mu.Lock()
	v.hits++
	hit := v.hits
	v.concurrent++
	if v.concurrent > v.maxConcurrent {
		v.maxConcurrent = v.concurrent
	}
	v.auth = r.Header.Get("Authorization")
	v.traceparent = r.Header.Get("traceparent")
	v.model = req.Model
	v.maxTokens = req.MaxTokens
	v.temperature = nil
	if req.Temperature != nil {
		value := *req.Temperature
		v.temperature = &value
	}
	v.tools = make([]string, 0, len(req.Tools))
	for _, tool := range req.Tools {
		v.tools = append(v.tools, tool.Function.Name)
	}
	block := v.block
	fail := hit <= v.failFirst
	v.mu.Unlock()

	defer func() {
		v.mu.Lock()
		v.concurrent--
		v.mu.Unlock()
	}()

	if block != nil {
		select {
		case <-block:
		case <-r.Context().Done():
			return
		}
	}
	if fail {
		http.Error(w, `{"error":{"message":"厂商临时故障"}}`, http.StatusInternalServerError)
		return
	}

	v.mu.Lock()
	text, tool := v.text, v.tool
	v.mu.Unlock()

	if req.Stream {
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
		if tool != nil {
			send(map[string]any{
				"model": "fake-1",
				"choices": []any{map[string]any{"delta": map[string]any{
					"tool_calls": []any{map[string]any{
						"index": 0, "id": tool.ID, "type": "function",
						"function": map[string]any{"name": tool.Name, "arguments": tool.Arguments},
					}},
				}}},
			})
		}
		runes := []rune(text)
		half := len(runes) / 2
		send(map[string]any{"model": "fake-1", "choices": []any{map[string]any{"delta": map[string]any{"content": string(runes[:half])}}}})
		send(map[string]any{"model": "fake-1", "choices": []any{map[string]any{"delta": map[string]any{"content": string(runes[half:])}}}})
		send(map[string]any{
			"model":   "fake-1",
			"choices": []any{},
			"usage": map[string]any{
				"prompt_tokens": 10, "completion_tokens": 5,
				"completion_tokens_details": map[string]any{"reasoning_tokens": 2},
			},
		})
		fmt.Fprint(w, "data: [DONE]\n\n")
		return
	}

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
		"usage": map[string]any{
			"prompt_tokens": 10, "completion_tokens": 5,
			"completion_tokens_details": map[string]any{"reasoning_tokens": 2},
		},
	})
}

func newServer(t *testing.T, seats int) (*modelserver.Server, *fakeVendor, *httptest.Server) {
	t.Helper()
	vendor := newFakeVendor(t)
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{
		Root:               root,
		ConfigurationsPath: filepath.Join(root, "configurations.json"),
		Client: &llm.Client{
			HTTP: vendor.srv.Client(),
			Key:  func(string) (string, error) { return "test-key", nil },
		},
		Seats: seats,
	})
	if err != nil {
		t.Fatalf("起 modelserver：%v", err)
	}
	front := httptest.NewServer(server.Handler())
	t.Cleanup(func() { _ = server.Close() })
	t.Cleanup(front.Close)
	return server, vendor, front
}

func chatBody(id, provider, text string, stream bool) string {
	payload := map[string]any{
		"id":       id,
		"provider": provider,
		"model":    "fake-1",
		"messages": []any{map[string]any{"role": "user", "text": text}},
	}
	if stream {
		payload["stream"] = true
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func send(front *httptest.Server, token, body string) (*http.Response, []byte, error) {
	request, err := http.NewRequest(http.MethodPost, front.URL+"/v1/chat", strings.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := front.Client().Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	return response, raw, err
}

func post(t *testing.T, front *httptest.Server, token, body string) (*http.Response, []byte) {
	t.Helper()
	response, raw, err := send(front, token, body)
	if err != nil {
		t.Fatalf("发请求：%v", err)
	}
	return response, raw
}

func TestChatNonStream(t *testing.T) {
	server, vendor, front := newServer(t, 2)

	response, raw := post(t, front, server.Token(), chatBody("req-1", vendor.URL(), "你好", false))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("回应读不出来：%v（%s）", err, raw)
	}
	if got.Text != "这一轮做完了。" {
		t.Fatalf("文本 = %q", got.Text)
	}
	if got.Usage.Input != 10 || got.Usage.Output != 5 {
		t.Fatalf("用量 = %+v，期望 input=10 output=5", got.Usage)
	}
	if got.Usage.Reasoning != 2 {
		t.Fatalf("思考 token 没透传：%+v", got.Usage)
	}
	if got.Replayed {
		t.Fatal("第一次调用不该标成回放")
	}
	if vendor.Hits() != 1 {
		t.Fatalf("厂商收到 %d 次，期望 1 次", vendor.Hits())
	}

	raw, err := os.ReadFile(filepath.Join(server.Root(), "usage.jsonl"))
	if err != nil {
		t.Fatalf("读账本：%v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 {
		t.Fatalf("账本有 %d 行，期望 1 行：%s", len(lines), raw)
	}
	var entry modelserver.UsageLine
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("账本行读不出来：%v", err)
	}
	if entry.ID != "req-1" || entry.Input != 10 || entry.Output != 5 {
		t.Fatalf("账本行 = %+v", entry)
	}
	if entry.Reasoning != 2 {
		t.Fatalf("账本没记录思考 token：%+v", entry)
	}
}

func TestChatStreamsDeltas(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	response, raw := post(t, front, server.Token(), chatBody("req-stream", vendor.URL(), "你好", true))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("Content-Type = %q", got)
	}
	deltas, done := parseSSE(t, string(raw))
	if len(deltas) < 2 {
		t.Fatalf("只收到 %d 个片段：%s", len(deltas), raw)
	}
	if strings.Join(deltas, "") != "这一轮做完了。" {
		t.Fatalf("片段拼起来 = %q", strings.Join(deltas, ""))
	}
	if done == nil || done.Response.Text != "这一轮做完了。" {
		t.Fatalf("收尾帧 = %+v", done)
	}
	if done.Response.Usage.Output != 5 || done.Response.Usage.Reasoning != 2 {
		t.Fatalf("流式收尾帧用量 = %+v", done.Response.Usage)
	}
}

type sseFrame struct {
	Done     bool                     `json:"done"`
	Response modelserver.ChatResponse `json:"response"`
	Error    string                   `json:"error"`
	Delta    string                   `json:"delta"`
}

func parseSSE(t *testing.T, body string) ([]string, *sseFrame) {
	t.Helper()
	var deltas []string
	var done *sseFrame
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var frame sseFrame
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &frame); err != nil {
			t.Fatalf("SSE 帧读不出来：%v（%s）", err, line)
		}
		if frame.Delta != "" {
			deltas = append(deltas, frame.Delta)
		}
		if frame.Done {
			copied := frame
			done = &copied
		}
	}
	return deltas, done
}

func TestSameIDReplaysWithoutCallingVendor(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	body := chatBody("req-2", vendor.URL(), "你好", false)

	if response, raw := post(t, front, server.Token(), body); response.StatusCode != http.StatusOK {
		t.Fatalf("第一次：%d %s", response.StatusCode, raw)
	}
	response, raw := post(t, front, server.Token(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("第二次：%d %s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("回应读不出来：%v", err)
	}
	if !got.Replayed {
		t.Fatal("第二次同一个 id 必须标成回放")
	}
	if vendor.Hits() != 1 {
		t.Fatalf("厂商收到 %d 次，期望 1 次（重发不该重复计费）", vendor.Hits())
	}
}

func TestSameIDDifferentContentConflicts(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	first := chatBody("req-3", vendor.URL(), "你好", false)
	second := chatBody("req-3", vendor.URL(), "换一句", false)

	if response, raw := post(t, front, server.Token(), first); response.StatusCode != http.StatusOK {
		t.Fatalf("第一次：%d %s", response.StatusCode, raw)
	}
	response, raw := post(t, front, server.Token(), second)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("状态码 %d，期望 409：%s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "已经用于") {
		t.Fatalf("错误没说清是 id 复用：%s", raw)
	}
}

func TestSeatsBoundConcurrency(t *testing.T) {
	server, vendor, front := newServer(t, 1)
	release := make(chan struct{})
	vendor.mu.Lock()
	vendor.block = release
	vendor.mu.Unlock()

	first := chatBody("req-seat-1", vendor.URL(), "一", false)
	second := chatBody("req-seat-2", vendor.URL(), "二", false)

	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		_, _, _ = send(front, server.Token(), first)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for vendor.Hits() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if vendor.Hits() != 1 {
		t.Fatalf("第一个请求没进厂商：hits=%d", vendor.Hits())
	}

	secondDone := make(chan struct{})
	go func() {
		defer close(secondDone)
		_, _, _ = send(front, server.Token(), second)
	}()
	time.Sleep(150 * time.Millisecond)
	if hits := vendor.Hits(); hits != 1 {
		t.Fatalf("座位是 1，第二个请求不该已经进厂商：hits=%d", hits)
	}

	close(release)
	<-firstDone
	<-secondDone
	if got := vendor.MaxConcurrent(); got != 1 {
		t.Fatalf("厂商侧最大并发 = %d，期望 1", got)
	}
}

func TestVendorFailureIsNotCached(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	vendor.mu.Lock()
	vendor.failFirst = 1
	vendor.mu.Unlock()

	body := chatBody("req-4", vendor.URL(), "你好", false)
	response, raw := post(t, front, server.Token(), body)
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("第一次状态码 %d，期望 502：%s", response.StatusCode, raw)
	}
	response, raw = post(t, front, server.Token(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("失败的调用被缓存了：%d %s", response.StatusCode, raw)
	}
	if vendor.Hits() != 2 {
		t.Fatalf("厂商收到 %d 次，期望 2 次（失败不缓存，重试要真的重试）", vendor.Hits())
	}
}

func TestAuthAndValidation(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	good := chatBody("req-5", vendor.URL(), "你好", false)

	if response, _ := post(t, front, "", good); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌：状态码 %d，期望 401", response.StatusCode)
	}
	if response, _ := post(t, front, "wrong", good); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("错令牌：状态码 %d，期望 401", response.StatusCode)
	}

	noID := chatBody("", vendor.URL(), "你好", false)
	if response, raw := post(t, front, server.Token(), noID); response.StatusCode != http.StatusBadRequest {
		t.Fatalf("缺 id：状态码 %d，期望 400：%s", response.StatusCode, raw)
	}

	badProvider := chatBody("req-6", "ftp://nothing", "你好", false)
	if response, raw := post(t, front, server.Token(), badProvider); response.StatusCode != http.StatusBadGateway {
		t.Fatalf("坏厂商：状态码 %d，期望 502：%s", response.StatusCode, raw)
	}
	if vendor.Hits() != 0 {
		t.Fatalf("被拒绝的请求不该打到厂商：hits=%d", vendor.Hits())
	}
}

func TestHealthNeedsNoToken(t *testing.T) {
	_, _, front := newServer(t, 3)
	response, err := front.Client().Get(front.URL + "/v1/health")
	if err != nil {
		t.Fatalf("探活：%v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d", response.StatusCode)
	}
	var health map[string]any
	if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
		t.Fatalf("探活回应读不出来：%v", err)
	}
	if health["ok"] != true || health["seats"].(float64) != 3 {
		t.Fatalf("探活 = %+v", health)
	}
}

func TestUsageReportsRequestsAndRecent(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	if response, raw := post(t, front, server.Token(), chatBody("req-usage", vendor.URL(), "你好", false)); response.StatusCode != http.StatusOK {
		t.Fatalf("先发一次对话：状态码 %d：%s", response.StatusCode, raw)
	}

	request, err := http.NewRequest(http.MethodGet, front.URL+"/v1/usage", nil)
	if err != nil {
		t.Fatalf("构造用量请求：%v", err)
	}
	request.Header.Set("Authorization", "Bearer "+server.Token())
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatalf("读用量：%v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d", response.StatusCode)
	}
	var usage struct {
		Requests *int              `json:"requests"`
		Recent   []json.RawMessage `json:"recent"`
	}
	if err := json.NewDecoder(response.Body).Decode(&usage); err != nil {
		t.Fatalf("用量回应读不出来：%v", err)
	}
	if usage.Requests == nil || *usage.Requests != 1 {
		t.Fatalf("requests = %v，期望 1", usage.Requests)
	}
	if len(usage.Recent) != 1 {
		t.Fatalf("recent 长度 %d，期望 1", len(usage.Recent))
	}
}
