package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"reassay/telemetry"
)

type Message struct {
	Role       string
	Text       string
	ToolCalls  []ToolCall
	ToolCallID string
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

type Request struct {
	Provider    string
	Model       string
	System      string
	Messages    []Message
	Tools       []Tool
	MaxTokens   int
	Temperature *float64
}

type Usage struct {
	Input      int
	CacheRead  int
	CacheWrite int
	Output     int
	Reasoning  int
}

type Response struct {
	Text      string
	Usage     Usage
	ToolCalls []ToolCall
	Model     string
	TTFT      time.Duration
	Raw       []byte
}

type Wire string

const (
	OpenAIChat      Wire = "openai-chat"
	OpenAIResponses Wire = "openai-responses"
	Anthropic       Wire = "anthropic"
	Gemini          Wire = "gemini"
)

type authKind string

const (
	authBearer    authKind = "bearer"
	authAnthropic authKind = "anthropic"
	authGoogle    authKind = "google"
)

type Vendor struct {
	BaseURL string
	Wire    Wire
	Auth    authKind
	Env     string
}

var Vendors = map[string]Vendor{
	"openai":     {"https://api.openai.com/v1", OpenAIChat, authBearer, "OPENAI_API_KEY"},
	"anthropic":  {"https://api.anthropic.com/v1", Anthropic, authAnthropic, "ANTHROPIC_API_KEY"},
	"gemini":     {"https://generativelanguage.googleapis.com/v1beta", Gemini, authGoogle, "GEMINI_API_KEY"},
	"openrouter": {"https://openrouter.ai/api/v1", OpenAIChat, authBearer, "OPENROUTER_API_KEY"},
	"deepseek":   {"https://api.deepseek.com/v1", OpenAIChat, authBearer, "DEEPSEEK_API_KEY"},
	"moonshot":   {"https://api.moonshot.cn/v1", OpenAIChat, authBearer, "MOONSHOT_API_KEY"},
	"kimi":       {"https://api.moonshot.cn/v1", OpenAIChat, authBearer, "MOONSHOT_API_KEY"},
	"qwen":       {"https://dashscope.aliyuncs.com/compatible-mode/v1", OpenAIChat, authBearer, "DASHSCOPE_API_KEY"},
}

type Client struct {
	HTTP *http.Client
	Key  func(provider string) (string, error)
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 180 * time.Second}}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) key(provider string, v Vendor) (string, error) {
	if c.Key != nil {
		return c.Key(provider)
	}
	if v.Env == "" {
		return "", fmt.Errorf("厂商 %s 没有约定密钥环境变量", provider)
	}
	k := os.Getenv(v.Env)
	if k == "" {
		return "", fmt.Errorf("%s 没设置（厂商 %s）", v.Env, provider)
	}
	return k, nil
}

func Call(ctx context.Context, c *Client, req Request) (*Response, error) {
	v, httpReq, err := prepare(ctx, c, req, false)
	if err != nil {
		return nil, err
	}
	raw, err := exchange(httpReq, httpClient(c), req.Provider)
	if err != nil {
		return nil, err
	}
	reply, err := decode(v.Wire, raw)
	if err != nil {
		return nil, err
	}
	reply.Raw = raw
	return reply, nil
}

func prepare(ctx context.Context, c *Client, req Request, stream bool) (Vendor, *http.Request, error) {
	if c == nil {
		c = NewClient()
	}
	if req.Model == "" {
		return Vendor{}, nil, fmt.Errorf("没有 model")
	}
	if len(req.Messages) == 0 && req.System == "" {
		return Vendor{}, nil, fmt.Errorf("没有消息可发")
	}

	v, err := resolve(req.Provider)
	if err != nil {
		return Vendor{}, nil, err
	}
	body, path, err := encode(v.Wire, req, stream)
	if err != nil {
		return Vendor{}, nil, err
	}

	url := strings.TrimRight(v.BaseURL, "/") + path
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Vendor{}, nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if stream {
		httpReq.Header.Set("Accept", "text/event-stream")
	}

	key, err := c.key(req.Provider, v)
	if err != nil {
		return Vendor{}, nil, err
	}
	switch v.Auth {
	case authBearer:
		httpReq.Header.Set("Authorization", "Bearer "+key)
	case authAnthropic:
		httpReq.Header.Set("x-api-key", key)
		httpReq.Header.Set("anthropic-version", "2023-06-01")
	case authGoogle:
		httpReq.Header.Set("x-goog-api-key", key)
	default:
		return Vendor{}, nil, fmt.Errorf("未知的鉴权方式 %q", v.Auth)
	}
	telemetry.From(ctx).Inject(ctx, httpReq.Header)
	return v, httpReq, nil
}

func httpClient(c *Client) *http.Client {
	if c == nil {
		return http.DefaultClient
	}
	return c.httpClient()
}

func exchange(httpReq *http.Request, hc *http.Client, provider string) ([]byte, error) {
	resp, err := hc.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s %s: %s", provider, resp.Status, snippet(raw))
	}
	return raw, nil
}

func resolve(provider string) (Vendor, error) {
	if v, ok := Vendors[provider]; ok {
		return v, nil
	}
	if strings.HasPrefix(provider, "http://") || strings.HasPrefix(provider, "https://") {
		return Vendor{BaseURL: provider, Wire: OpenAIChat, Auth: authBearer, Env: "LLM_API_KEY"}, nil
	}
	return Vendor{}, fmt.Errorf("不认识的厂商 %q：要么写进 Vendors，要么直接给 http(s) 地址", provider)
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

func decodeJSON(b []byte, v any) error {
	return json.Unmarshal(b, v)
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
