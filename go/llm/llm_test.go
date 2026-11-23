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
		t.Fatalf("请求体不是 JSON：%v\n%s", err, b)
	}
	return m
}

func TestOpenAIChatCall(t *testing.T) {
	srv, c := fake(t, `{
		"model":"deepseek-flash",
		"choices":[{"message":{"content":"你好"}}],
		"usage":{"prompt_tokens":100,"completion_tokens":7,
		         "completion_tokens_details":{"reasoning_tokens":3},
		         "prompt_tokens_details":{"cached_tokens":80}}
	}`)
	register(t, "test-oai", srv.URL, OpenAIChat, authBearer)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-oai",
		Model:    "deepseek-flash",
		System:   "你是助手",
		Messages: []Message{{Role: "user", Text: "在吗"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/chat/completions" {
		t.Fatalf("路径 = %q", c.path)
	}
	if got := c.header.Get("Authorization"); got != "Bearer sk-test" {
		t.Fatalf("鉴权头 = %q", got)
	}
	body := decodeBody(t, c.body)
	msgs := body["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("system 应当单独成一条，得到 %d 条", len(msgs))
	}
	if msgs[0].(map[string]any)["role"] != "system" {
		t.Fatalf("第一条应当是 system：%v", msgs[0])
	}
	if resp.Text != "你好" || resp.Model != "deepseek-flash" {
		t.Fatalf("回应解析不对：%+v", resp)
	}
	if resp.Usage.Input != 20 || resp.Usage.CacheRead != 80 || resp.Usage.Output != 7 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}
	if resp.Usage.Reasoning != 3 {
		t.Fatalf("思考 token 没解析：%+v", resp.Usage)
	}
}

func TestAnthropicCall(t *testing.T) {
	srv, c := fake(t, `{
		"model":"claude-x",
		"content":[{"type":"text","text":"好"},{"type":"text","text":"的"}],
		"usage":{"input_tokens":12,"output_tokens":3,"cache_read_input_tokens":900}
	}`)
	register(t, "test-anth", srv.URL, Anthropic, authAnthropic)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-anth",
		Model:    "claude-x",
		System:   "你是助手",
		Messages: []Message{{Role: "user", Text: "在吗"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/messages" {
		t.Fatalf("路径 = %q", c.path)
	}
	if c.header.Get("x-api-key") != "sk-test" {
		t.Fatalf("鉴权头不对：%v", c.header)
	}
	if c.header.Get("anthropic-version") == "" {
		t.Fatal("缺 anthropic-version")
	}
	body := decodeBody(t, c.body)
	if body["system"] != "你是助手" {
		t.Fatalf("system 应当独立成字段：%v", body["system"])
	}
	if body["max_tokens"].(float64) != 1024 {
		t.Fatalf("max_tokens = %v", body["max_tokens"])
	}
	if resp.Text != "好的" {
		t.Fatalf("多块文本应当拼接，得到 %q", resp.Text)
	}
	if resp.Usage.Input != 12 || resp.Usage.CacheRead != 900 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}
}

func TestGeminiCall(t *testing.T) {
	srv, c := fake(t, `{
		"modelVersion":"gemini-x",
		"candidates":[{"content":{"parts":[{"text":"在"}]}}],
		"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":5,"thoughtsTokenCount":2,"cachedContentTokenCount":64}
	}`)
	register(t, "test-gem", srv.URL, Gemini, authGoogle)

	temp := 0.2
	resp, err := Call(context.Background(), client(), Request{
		Provider:    "test-gem",
		Model:       "gemini-x",
		System:      "你是助手",
		Messages:    []Message{{Role: "user", Text: "在吗"}, {Role: "assistant", Text: "在"}, {Role: "user", Text: "好"}},
		MaxTokens:   256,
		Temperature: &temp,
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/models/gemini-x:generateContent" {
		t.Fatalf("路径 = %q", c.path)
	}
	if c.header.Get("x-goog-api-key") != "sk-test" {
		t.Fatalf("鉴权头不对：%v", c.header)
	}
	body := decodeBody(t, c.body)
	if body["systemInstruction"] == nil {
		t.Fatal("system 应当放进 systemInstruction")
	}
	roles := []string{}
	for _, x := range body["contents"].([]any) {
		roles = append(roles, x.(map[string]any)["role"].(string))
	}
	if strings.Join(roles, ",") != "user,model,user" {
		t.Fatalf("角色映射不对：%v", roles)
	}
	cfg := body["generationConfig"].(map[string]any)
	if cfg["maxOutputTokens"].(float64) != 256 || cfg["temperature"].(float64) != 0.2 {
		t.Fatalf("生成参数不对：%v", cfg)
	}
	if resp.Usage.Input != 36 || resp.Usage.CacheRead != 64 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}
	if resp.Usage.Output != 7 || resp.Usage.Reasoning != 2 {
		t.Fatalf("Gemini 输出应当含思考且思考单列：%+v", resp.Usage)
	}
}

func TestOpenAIResponsesCall(t *testing.T) {
	srv, c := fake(t, `{
		"model":"gpt-x",
		"output":[{"type":"reasoning"},{"type":"message","content":[
			{"type":"output_text","text":"答"},{"type":"output_text","text":"案"}]}],
		"usage":{"input_tokens":50,"output_tokens":2,"input_tokens_details":{"cached_tokens":32},
		         "output_tokens_details":{"reasoning_tokens":1}}
	}`)
	register(t, "test-resp", srv.URL, OpenAIResponses, authBearer)

	resp, err := Call(context.Background(), client(), Request{
		Provider: "test-resp",
		Model:    "gpt-x",
		System:   "你是助手",
		Messages: []Message{{Role: "user", Text: "问"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.path != "/responses" {
		t.Fatalf("路径 = %q", c.path)
	}
	body := decodeBody(t, c.body)
	if body["instructions"] != "你是助手" {
		t.Fatalf("instructions = %v", body["instructions"])
	}
	if !strings.Contains(body["input"].(string), "问") {
		t.Fatalf("input = %v", body["input"])
	}
	if resp.Text != "答案" {
		t.Fatalf("只该拼 output_text，得到 %q", resp.Text)
	}
	if resp.Usage.Input != 18 {
		t.Fatalf("用量没对齐：%+v", resp.Usage)
	}
	if resp.Usage.Output != 2 || resp.Usage.Reasoning != 1 {
		t.Fatalf("Responses 思考 token 没解析：%+v", resp.Usage)
	}
}

func TestErrorStatusCarriesBody(t *testing.T) {
	srv, _ := fake(t, `{"error":{"message":"余额不足"}}`)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		io.WriteString(w, `{"error":{"message":"余额不足"}}`)
	})
	register(t, "test-402", srv.URL, OpenAIChat, authBearer)

	_, err := Call(context.Background(), client(), Request{
		Provider: "test-402", Model: "m",
		Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err == nil || !strings.Contains(err.Error(), "余额不足") {
		t.Fatalf("错误里应当带厂商的原话，得到 %v", err)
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
		t.Fatalf("应当说清缺哪个环境变量，得到 %v", err)
	}
}

func TestUnknownProviderIsRefused(t *testing.T) {
	_, err := Call(context.Background(), client(), Request{
		Provider: "不存在的厂", Model: "m", Messages: []Message{{Role: "user", Text: "x"}},
	})
	if err == nil {
		t.Fatal("未知厂商被接受了")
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
		t.Fatalf("路径 %q 或文本 %q 不对", c.path, resp.Text)
	}
}

func TestEmptyRequestIsRefused(t *testing.T) {
	c := client()
	if _, err := Call(context.Background(), c, Request{Provider: "deepseek", Messages: []Message{{Role: "user", Text: "x"}}}); err == nil {
		t.Fatal("没有 model 被接受了")
	}
	if _, err := Call(context.Background(), c, Request{Provider: "deepseek", Model: "m"}); err == nil {
		t.Fatal("没有消息被接受了")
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
		t.Fatalf("这里本来就该是空字符串，得到 %q", resp.Text)
	}
}
