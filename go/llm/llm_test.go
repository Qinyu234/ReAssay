package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type capture struct {
	path   string
	query  string
	header http.Header
	body   []byte
}

func fake(t *testing.T, reply string) (*httptest.Server, *capture) {
	t.Helper()
	c := &capture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.path = r.URL.Path
		c.header = r.Header.Clone()
		c.body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, c
}

func register(t *testing.T, name, base string, w Wire, a authKind) {
	t.Helper()
	Vendors[name] = Vendor{BaseURL: base, Wire: w, Auth: a, Env: "TEST_KEY"}
	t.Cleanup(func() { delete(Vendors, name) })
}

func client() *Client {
	return &Client{HTTP: http.DefaultClient, Key: func(string) (string, error) { return "sk-test", nil }}
}

func decodeBody(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("request body is not JSON: %v\n%s", err, b)
	}
	return m
}

func TestOpenAIChatCall(t *testing.T) {
	srv, c := fake(t, `{
		"model":"deepseek-flash",
		"choices":[{"message":{"content":"hello"}}],
		"usage":{"prompt_tokens":100,"completion_tokens":7,
		         "completion_tokens_details":{"reasoning_tokens":3},
		         "prompt_tokens_details":{"cached_tokens":80}}
	}`)
	register(t, "test-oai", srv.URL, OpenAIChat, authBearer)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-oai",
		Model:    "deepseek-flash",
		System:   "you are an assistant",
		Messages: []Message{{Role: "user", Text: "are you there"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/chat/completions" {
		t.Fatalf("path = %q", c.path)
	}
	if got := c.header.Get("Authorization"); got != "Bearer sk-test" {
		t.Fatalf("auth header = %q", got)
	}
	body := decodeBody(t, c.body)
	msgs := body["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("system should be its own message, got %d", len(msgs))
	}
	if msgs[0].(map[string]any)["role"] != "system" {
		t.Fatalf("first message should be system: %v", msgs[0])
	}
	if resp.Text != "hello" || resp.Model != "deepseek-flash" {
		t.Fatalf("response parsing is wrong: %+v", resp)
	}
	if resp.Usage.Input != 20 || resp.Usage.CacheRead != 80 || resp.Usage.Output != 7 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}
	if resp.Usage.Reasoning != 3 {
		t.Fatalf("reasoning tokens were not parsed: %+v", resp.Usage)
	}
}

func TestAnthropicCall(t *testing.T) {
	srv, c := fake(t, `{
		"model":"claude-x",
		"content":[{"type":"text","text":"O"},{"type":"text","text":"K"}],
		"usage":{"input_tokens":12,"output_tokens":3,"cache_read_input_tokens":900}
	}`)
	register(t, "test-anth", srv.URL, Anthropic, authAnthropic)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-anth",
		Model:    "claude-x",
		System:   "you are an assistant",
		Messages: []Message{{Role: "user", Text: "are you there"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/messages" {
		t.Fatalf("path = %q", c.path)
	}
	if c.header.Get("x-api-key") != "sk-test" {
		t.Fatalf("auth header is wrong: %v", c.header)
	}
	if c.header.Get("anthropic-version") == "" {
		t.Fatal("missing anthropic-version")
	}
	body := decodeBody(t, c.body)
	if body["system"] != "you are an assistant" {
		t.Fatalf("system should be a separate field: %v", body["system"])
	}
	if body["max_tokens"].(float64) != 1024 {
		t.Fatalf("max_tokens = %v", body["max_tokens"])
	}
	if resp.Text != "OK" {
		t.Fatalf("multiple text blocks should be concatenated, got %q", resp.Text)
	}
	if resp.Usage.Input != 12 || resp.Usage.CacheRead != 900 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}
}

func TestGeminiCall(t *testing.T) {
	srv, c := fake(t, `{
		"modelVersion":"gemini-x",
		"candidates":[{"content":{"parts":[{"text":"here"}]}}],
		"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":5,"thoughtsTokenCount":2,"cachedContentTokenCount":64}
	}`)
	register(t, "test-gem", srv.URL, Gemini, authGoogle)

	temp := 0.2
	resp, err := Call(context.Background(), client(), Request{
		Provider:    "test-gem",
		Model:       "gemini-x",
		System:      "you are an assistant",
		Messages:    []Message{{Role: "user", Text: "are you there"}, {Role: "assistant", Text: "here"}, {Role: "user", Text: "fine"}},
		MaxTokens:   256,
		Temperature: &temp,
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/models/gemini-x:generateContent" {
		t.Fatalf("path = %q", c.path)
	}
	if c.header.Get("x-goog-api-key") != "sk-test" {
		t.Fatalf("auth header is wrong: %v", c.header)
	}
	body := decodeBody(t, c.body)
	if body["systemInstruction"] == nil {
		t.Fatal("system should be placed in systemInstruction")
	}
	roles := []string{}
	for _, x := range body["contents"].([]any) {
		roles = append(roles, x.(map[string]any)["role"].(string))
	}
	if strings.Join(roles, ",") != "user,model,user" {
		t.Fatalf("role mapping is wrong: %v", roles)
	}
	cfg := body["generationConfig"].(map[string]any)
	if cfg["maxOutputTokens"].(float64) != 256 || cfg["temperature"].(float64) != 0.2 {
		t.Fatalf("generation parameters are wrong: %v", cfg)
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}
	if resp.Usage.Output != 7 || resp.Usage.Reasoning != 2 {
		t.Fatalf("Gemini output should include reasoning and report it separately: %+v", resp.Usage)
	}
}

func TestOpenAIResponsesCall(t *testing.T) {
	srv, c := fake(t, `{
		"model":"gpt-x",
		"output":[{"type":"reasoning"},{"type":"message","content":[
			{"type":"output_text","text":"an"},{"type":"output_text","text":"swer"}]}],
		"usage":{"input_tokens":50,"output_tokens":2,"input_tokens_details":{"cached_tokens":32},
		         "output_tokens_details":{"reasoning_tokens":1}}
	}`)
	register(t, "test-resp", srv.URL, OpenAIResponses, authBearer)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-resp",
		Model:    "gpt-x",
		System:   "you are an assistant",
		Messages: []Message{{Role: "user", Text: "question"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/responses" {
		t.Fatalf("path = %q", c.path)
	}
	body := decodeBody(t, c.body)
	if body["instructions"] != "you are an assistant" {
		t.Fatalf("instructions = %v", body["instructions"])
	}
	if !strings.Contains(body["input"].(string), "question") {
		t.Fatalf("input = %v", body["input"])
	}
	if resp.Text != "answer" {
		t.Fatalf("only output_text should be concatenated, got %q", resp.Text)
	}
	if resp.Usage.Input != 18 {
		t.Fatalf("usage is not aligned: %+v", resp.Usage)
	}
	if resp.Usage.Output != 2 || resp.Usage.Reasoning != 1 {
		t.Fatalf("Responses reasoning tokens were not parsed: %+v", resp.Usage)
	}
}

func TestErrorStatusCarriesBody(t *testing.T) {
	srv, _ := fake(t, `{"error":{"message":"insufficient balance"}}`)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		io.WriteString(w, `{"error":{"message":"insufficient balance"}}`)
	})
	register(t, "test-402", srv.URL, OpenAIChat, authBearer)

	_, err := Call(context.Background(), client(), Request{
		Provider: "test-402", Model: "m",
		Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err == nil || !strings.Contains(err.Error(), "insufficient balance") {
		t.Fatalf("the error should include the vendor's original message, got %v", err)
	}
}

func TestMissingKeyIsReported(t *testing.T) {
	srv, _ := fake(t, `{}`)
	register(t, "test-nokey", srv.URL, OpenAIChat, authBearer)
	Vendors["test-nokey"] = Vendor{BaseURL: srv.URL, Wire: OpenAIChat, Auth: authBearer, Env: "REASSAY_NO_SUCH_ENV"}

	c := &Client{HTTP: http.DefaultClient}
	_, err := Call(context.Background(), c, Request{
		Provider: "test-nokey", Model: "m", Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err == nil || !strings.Contains(err.Error(), "REASSAY_NO_SUCH_ENV") {
		t.Fatalf("the error should say which environment variable is missing, got %v", err)
	}
}

func TestUnknownProviderIsRefused(t *testing.T) {
	_, err := Call(context.Background(), client(), Request{
		Provider: "missing-vendor", Model: "m", Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err == nil {
		t.Fatal("an unknown provider was accepted")
	}
}

func TestHTTPProviderUsesOpenAIChat(t *testing.T) {
	srv, c := fake(t, `{"model":"local","choices":[{"message":{"content":"ok"}}],"usage":{}}`)

	resp, err := Call(context.Background(), client(), Request{
		Provider: srv.URL, Model: "local",
		Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/chat/completions" || resp.Text != "ok" {
		t.Fatalf("path %q or text %q is wrong", c.path, resp.Text)
	}
}

func TestEmptyRequestIsRefused(t *testing.T) {
	c := client()
	if _, err := Call(context.Background(), c, Request{Provider: "deepseek", Messages: []Message{{Role: "user", Text: "x"}}}); err == nil {
		t.Fatal("a request without a model was accepted")
	}
	if _, err := Call(context.Background(), c, Request{Provider: "deepseek", Model: "m"}); err == nil {
		t.Fatal("a request without messages was accepted")
	}
}

func TestEmptyReplyIsAnError(t *testing.T) {
	srv, _ := fake(t, `{"model":"m","choices":[{"message":{"content":""}}]}`)
	register(t, "test-empty", srv.URL, OpenAIChat, authBearer)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-empty", Model: "m", Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "" {
		t.Fatalf("this should be an empty string, got %q", resp.Text)
	}
}
