// Package llm 是模型调用本身：给定消息，打一个 HTTP 请求，拿回文本。
//
// 全部复杂度都在一个地方——四种 wire 的字段不一样（见 core/MODELSERVER.md §6）。
// 除此之外没有别的东西：没有服务注册、没有承诺、没有需要重建的记录。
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
)

// Message 是一条对话消息。
type Message struct {
	// Role 是 user / assistant / tool。system 单独放在 Request.System：
	// 三家 wire 都把它放在消息数组外面，混进去反而要到处特殊判断。
	Role string
	Text string
	// ToolCalls 只有 assistant 有：这一轮它想调什么。
	ToolCalls []ToolCall
	// ToolCallID 只有 tool 有：这条结果对应哪一次调用。
	ToolCallID string
}

// ToolCall 是模型要求的一次工具调用。
type ToolCall struct {
	ID string
	// Name 是工具名，目前只有一个：bash。
	Name string
	// Arguments 是**原样**的 JSON 字符串。不要在这里解成 map：
	// 各家对同一个 schema 的序列化不同，解了再拼回去就会变，模型看到的就是另一个调用。
	Arguments string
}

// Tool 是注册给模型的工具定义（参数表是 JSON Schema）。
type Tool struct {
	Name        string
	Description string
	// Parameters 是 JSON Schema 原文。
	Parameters json.RawMessage
}

// Request 是一次调用。
type Request struct {
	// Provider 是厂商名，决定 base URL、wire 形状和鉴权方式。
	Provider string
	// Model 是厂商那边的模型名，原样传过去，不做白名单校验。
	Model  string
	System string
	// Messages 依次排列，最后一条通常是 user。
	Messages []Message
	// Tools 是这一轮注册给模型的工具。目前只有一个 bash。
	Tools []Tool
	// MaxTokens 为 0 时不传，由厂商用默认值。
	MaxTokens int
	// Temperature 为 nil 时不传。
	Temperature *float64
}

// Usage 是统一后的用量。
//
// Input **不含** CacheRead——这是唯一能把各家对齐的定义，
// 因为 Anthropic 的 input_tokens 本来就不含，另外两家含。换算在 wire 层做。
type Usage struct {
	Input     int
	CacheRead int
	// CacheWrite 是写入缓存的 token 数。Anthropic / Qwen 显式缓存按它收费，
	// Kimi 单独计价，DeepSeek 恒为 0。
	CacheWrite int
	Output     int
}

// Response 是拿回来的东西。
type Response struct {
	Text  string
	Usage Usage
	// ToolCalls 是这一轮模型要求调用的工具。非空时 Text 可能为空。
	ToolCalls []ToolCall
	// Model 是厂商回报的模型名。它可能和请求里的不同（例如 Anthropic 兼容端点会改写），
	// 所以以回应为准，不以请求为准。
	Model string
	// TTFT 是首 token 到达的耗时。0 表示没测到（非流式，或这个 wire 没实现流式）。
	//
	// 它必须由流算出来：不读第一个 token，就不知道它是什么时候到的。
	TTFT time.Duration
	// Raw 是原始回应体。解码只挑自己认识的字段，剩下的信息在 Raw 里，
	// 需要时（字段对不上、想加新字段）用它，而不是再猜一遍文档。
	Raw []byte
}

// Wire 是请求/响应的字节形状。
type Wire string

const (
	OpenAIChat      Wire = "openai-chat"
	OpenAIResponses Wire = "openai-responses"
	Anthropic       Wire = "anthropic"
	Gemini          Wire = "gemini"
)

// authKind 决定密钥怎么带。
type authKind string

const (
	authBearer    authKind = "bearer"    // Authorization: Bearer
	authAnthropic authKind = "anthropic" // x-api-key + anthropic-version
	authGoogle    authKind = "google"    // x-goog-api-key
)

// Vendor 是数据，不是代码：换厂商只动这张表。
type Vendor struct {
	BaseURL string
	Wire    Wire
	Auth    authKind
	// Env 是读密钥的环境变量名。
	Env string
}

// Vendors 是已知厂商。BaseURL 已经包含版本段（/v1 之类）。
//
// openai-chat 是基准：绝大多数厂商和所有自建网关都长这样，另外三种是偏离。
// 不在表里的也能用——Provider 直接填 http(s) 地址，就按基准形状发。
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

// Client 只做两件事：发请求、拿密钥。
type Client struct {
	HTTP *http.Client
	// Key 返回某个厂商的密钥。为 nil 时按 Vendors 表里的 Env 读环境变量。
	Key func(provider string) (string, error)
}

// NewClient 造一个能用的 client。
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

// Call 打一次请求，等完整回应。
//
// Provider 可以是 Vendors 里的名字，也可以直接是一个 http(s) 地址
// （此时 wire 用 openai-chat，鉴权用 bearer）——自建 vLLM、one-api 之类的网关常见。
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

// prepare 把一次调用变成可以发出去的 http 请求。Call 和 Stream 共用它，
// 差别只有一个：要不要在 body 里要流。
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
	return v, httpReq, nil
}

func httpClient(c *Client) *http.Client {
	if c == nil {
		return http.DefaultClient
	}
	return c.httpClient()
}

// exchange 发出去，把整个 body 读回来。非 2xx 一律当错误，并把厂商原话带上。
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

// snippet 让错误信息能看清厂商说了什么，但不要把整个 body 打出来。
func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

// decodeJSON 是内部用的严格解码：多字段不影响，未知字段忽略。
func decodeJSON(b []byte, v any) error {
	return json.Unmarshal(b, v)
}

// marshal 把请求体编出来。不转义 HTML——提示词里的 < > 原样发出去。
func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
