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
	v := &fakeVendor{text: "done for this round."}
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
		http.Error(w, `{"error":{"message":"temporary vendor failure"}}`, http.StatusInternalServerError)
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
		t.Fatalf("start modelserver: %v", err)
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
		t.Fatalf("send request: %v", err)
	}
	return response, raw
}

func TestChatNonStream(t *testing.T) {
	server, vendor, front := newServer(t, 2)

	response, raw := post(t, front, server.Token(), chatBody("req-1", vendor.URL(), "hello", false))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the response: %v (%s)", err, raw)
	}
	if got.Text != "done for this round." {
		t.Fatalf("text = %q", got.Text)
	}
	if got.Usage.Input != 10 || got.Usage.Output != 5 {
		t.Fatalf("usage = %+v, want input=10 output=5", got.Usage)
	}
	if got.Usage.Reasoning != 2 {
		t.Fatalf("reasoning tokens were not passed through: %+v", got.Usage)
	}
	if got.Replayed {
		t.Fatal("the first call should not be marked as a replay")
	}
	if vendor.Hits() != 1 {
		t.Fatalf("vendor received %d requests, want 1", vendor.Hits())
	}

	raw, err := os.ReadFile(filepath.Join(server.Root(), "usage.jsonl"))
	if err != nil {
		t.Fatalf("read ledger: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 {
		t.Fatalf("ledger has %d lines, want 1: %s", len(lines), raw)
	}
	var entry modelserver.UsageLine
	if err := json.Unmarshal([]byte(lines[0]), &entry); err != nil {
		t.Fatalf("cannot decode the ledger entry: %v", err)
	}
	if entry.ID != "req-1" || entry.Input != 10 || entry.Output != 5 {
		t.Fatalf("ledger entry = %+v", entry)
	}
	if entry.Reasoning != 2 {
		t.Fatalf("the ledger did not record reasoning tokens: %+v", entry)
	}
}

func TestChatStreamsDeltas(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	response, raw := post(t, front, server.Token(), chatBody("req-stream", vendor.URL(), "hello", true))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("Content-Type = %q", got)
	}
	deltas, done := parseSSE(t, string(raw))
	if len(deltas) < 2 {
		t.Fatalf("received only %d chunks: %s", len(deltas), raw)
	}
	if strings.Join(deltas, "") != "done for this round." {
		t.Fatalf("concatenated chunks = %q", strings.Join(deltas, ""))
	}
	if done == nil || done.Response.Text != "done for this round." {
		t.Fatalf("final frame = %+v", done)
	}
	if done.Response.Usage.Output != 5 || done.Response.Usage.Reasoning != 2 {
		t.Fatalf("streaming final frame usage = %+v", done.Response.Usage)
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
			t.Fatalf("cannot read SSE frame: %v (%s)", err, line)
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
	body := chatBody("req-2", vendor.URL(), "hello", false)

	if response, raw := post(t, front, server.Token(), body); response.StatusCode != http.StatusOK {
		t.Fatalf("first call: %d %s", response.StatusCode, raw)
	}
	response, raw := post(t, front, server.Token(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("second call: %d %s", response.StatusCode, raw)
	}
	var got modelserver.ChatResponse
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("cannot decode the response: %v", err)
	}
	if !got.Replayed {
		t.Fatal("a second call with the same id must be marked as a replay")
	}
	if vendor.Hits() != 1 {
		t.Fatalf("vendor received %d requests, want 1 (a resend must not be billed twice)", vendor.Hits())
	}
}

func TestSameIDDifferentContentConflicts(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	first := chatBody("req-3", vendor.URL(), "hello", false)
	second := chatBody("req-3", vendor.URL(), "say something else", false)

	if response, raw := post(t, front, server.Token(), first); response.StatusCode != http.StatusOK {
		t.Fatalf("first call: %d %s", response.StatusCode, raw)
	}
	response, raw := post(t, front, server.Token(), second)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status code %d, want 409: %s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "already used") {
		t.Fatalf("the error does not explain the id reuse: %s", raw)
	}
}

func TestSeatsBoundConcurrency(t *testing.T) {
	server, vendor, front := newServer(t, 1)
	release := make(chan struct{})
	vendor.mu.Lock()
	vendor.block = release
	vendor.mu.Unlock()

	first := chatBody("req-seat-1", vendor.URL(), "one", false)
	second := chatBody("req-seat-2", vendor.URL(), "two", false)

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
		t.Fatalf("the first request did not reach the vendor: hits=%d", vendor.Hits())
	}

	secondDone := make(chan struct{})
	go func() {
		defer close(secondDone)
		_, _, _ = send(front, server.Token(), second)
	}()
	time.Sleep(150 * time.Millisecond)
	if hits := vendor.Hits(); hits != 1 {
		t.Fatalf("the seat count is 1, so the second request should not have reached the vendor yet: hits=%d", hits)
	}

	close(release)
	<-firstDone
	<-secondDone
	if got := vendor.MaxConcurrent(); got != 1 {
		t.Fatalf("maximum vendor concurrency = %d, want 1", got)
	}
}

func TestVendorFailureIsNotCached(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	vendor.mu.Lock()
	vendor.failFirst = 1
	vendor.mu.Unlock()

	body := chatBody("req-4", vendor.URL(), "hello", false)
	response, raw := post(t, front, server.Token(), body)
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("first status code %d, want 502: %s", response.StatusCode, raw)
	}
	response, raw = post(t, front, server.Token(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("a failed call was cached: %d %s", response.StatusCode, raw)
	}
	if vendor.Hits() != 2 {
		t.Fatalf("vendor received %d requests, want 2 (failures are not cached, so a retry must really retry)", vendor.Hits())
	}
}

func TestAuthAndValidation(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	good := chatBody("req-5", vendor.URL(), "hello", false)

	if response, _ := post(t, front, "", good); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: status code %d, want 401", response.StatusCode)
	}
	if response, _ := post(t, front, "wrong", good); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong token: status code %d, want 401", response.StatusCode)
	}

	noID := chatBody("", vendor.URL(), "hello", false)
	if response, raw := post(t, front, server.Token(), noID); response.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing id: status code %d, want 400: %s", response.StatusCode, raw)
	}

	badProvider := chatBody("req-6", "ftp://nothing", "hello", false)
	if response, raw := post(t, front, server.Token(), badProvider); response.StatusCode != http.StatusBadGateway {
		t.Fatalf("bad vendor: status code %d, want 502: %s", response.StatusCode, raw)
	}
	if vendor.Hits() != 0 {
		t.Fatalf("rejected requests should not reach the vendor: hits=%d", vendor.Hits())
	}
}

func TestHealthNeedsNoToken(t *testing.T) {
	_, _, front := newServer(t, 3)
	response, err := front.Client().Get(front.URL + "/v1/health")
	if err != nil {
		t.Fatalf("health check: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d", response.StatusCode)
	}
	var health map[string]any
	if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
		t.Fatalf("cannot decode the health response: %v", err)
	}
	if health["ok"] != true || health["seats"].(float64) != 3 {
		t.Fatalf("health = %+v", health)
	}
}

func TestUsageReportsRequestsAndRecent(t *testing.T) {
	server, vendor, front := newServer(t, 2)
	if response, raw := post(t, front, server.Token(), chatBody("req-usage", vendor.URL(), "hello", false)); response.StatusCode != http.StatusOK {
		t.Fatalf("send a chat first: status code %d: %s", response.StatusCode, raw)
	}

	request, err := http.NewRequest(http.MethodGet, front.URL+"/v1/usage", nil)
	if err != nil {
		t.Fatalf("build usage request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer "+server.Token())
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatalf("read usage: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d", response.StatusCode)
	}
	var usage struct {
		Requests *int              `json:"requests"`
		Recent   []json.RawMessage `json:"recent"`
	}
	if err := json.NewDecoder(response.Body).Decode(&usage); err != nil {
		t.Fatalf("cannot decode the usage response: %v", err)
	}
	if usage.Requests == nil || *usage.Requests != 1 {
		t.Fatalf("requests = %v, want 1", usage.Requests)
	}
	if len(usage.Recent) != 1 {
		t.Fatalf("recent length %d, want 1", len(usage.Recent))
	}
}
