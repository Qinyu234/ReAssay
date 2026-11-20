package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

// 四种 wire 的编解码。这是整个包里唯一必须逐字段对着文档和 PI 的实现写的地方。

// encode 返回请求体和路径。stream 影响 body 里的字段和 gemini 的 URL。
func encode(w Wire, req Request, stream bool) (body []byte, path string, err error) {
	if len(req.Tools) > 0 && w != OpenAIChat {
		// 三种 wire 的工具格式完全不同（tools/tool_calls、tool_use/tool_result、
		// functionDeclarations/functionCall）。没写就不假装能发——
		// 悄悄把 tools 丢掉，模型会以为自己没有工具，而你以为它看过。
		return nil, "", fmt.Errorf("工具调用目前只支持 openai 形状（%s 还没实现）", w)
	}
	switch w {
	case OpenAIChat:
		return encodeOpenAIChat(req, stream)
	case OpenAIResponses:
		return encodeOpenAIResponses(req, stream)
	case Anthropic:
		return encodeAnthropic(req, stream)
	case Gemini:
		return encodeGemini(req, stream)
	default:
		return nil, "", fmt.Errorf("未知的 wire %q", w)
	}
}

func decode(w Wire, raw []byte) (*Response, error) {
	switch w {
	case OpenAIChat:
		return decodeOpenAIChat(raw)
	case OpenAIResponses:
		return decodeOpenAIResponses(raw)
	case Anthropic:
		return decodeAnthropic(raw)
	case Gemini:
		return decodeGemini(raw)
	default:
		return nil, fmt.Errorf("未知的 wire %q", w)
	}
}

// —— openai-chat（基准形状）——

// openAIChatBody 也用于所有「OpenAI 兼容」的厂商（DeepSeek、Kimi、Qwen、聚合商）。
type openAIChatBody struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature *float64      `json:"temperature,omitempty"`
	Tools       []chatTool    `json:"tools,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
	// 不加 stream_options，最后一帧里没有 usage，token 数就只能靠估算。
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// assistant 要调工具时带这个；openai 要求 content 同时存在（可以是空串）。
	ToolCalls []chatToolCall `json:"tool_calls,omitempty"`
	// tool 消息必须指回是哪一次调用。
	ToolCallID string `json:"tool_call_id,omitempty"`
}

type chatToolCall struct {
	// Index 只在流式里出现：一帧一个片段，靠它把片段拼回一次调用。
	Index    int    `json:"index,omitempty"`
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"function"`
}

type chatTool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

func toChatMessage(m Message) chatMessage {
	cm := chatMessage{Role: m.Role, Content: m.Text, ToolCallID: m.ToolCallID}
	for _, tc := range m.ToolCalls {
		var c chatToolCall
		c.ID = tc.ID
		c.Type = "function"
		c.Function.Name = tc.Name
		c.Function.Arguments = tc.Arguments
		cm.ToolCalls = append(cm.ToolCalls, c)
	}
	return cm
}

func encodeOpenAIChat(req Request, stream bool) ([]byte, string, error) {
	msgs := make([]chatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, toChatMessage(m))
	}
	b := openAIChatBody{
		Model:       req.Model,
		Messages:    msgs,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
	}
	for _, t := range req.Tools {
		var ct chatTool
		ct.Type = "function"
		ct.Function.Name = t.Name
		ct.Function.Description = t.Description
		ct.Function.Parameters = t.Parameters
		b.Tools = append(b.Tools, ct)
	}
	if stream {
		b.Stream = true
		b.StreamOptions = &streamOptions{IncludeUsage: true}
	}
	body, err := marshal(b)
	return body, "/chat/completions", err
}

// openAIChatUsage 是「OpenAI 兼容」各家用量字段的并集。
//
// 命中数有三个可能的落点，必须都认（照 PI 的 parseChunkUsage）：
//   - prompt_tokens_details.cached_tokens —— OpenAI / OpenRouter
//   - prompt_cache_hit_tokens            —— DeepSeek（在 usage 顶层）
//   - cached_tokens                      —— Kimi（在 usage 顶层）
//
// 只认第一个的话，DeepSeek 的命中会永远显示 0——「看着没命中」和「真没命中」
// 分不开，这是最坏的一种错。
type openAIChatUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens     int `json:"cached_tokens"`
		CacheWriteTokens int `json:"cache_write_tokens"`
	} `json:"prompt_tokens_details"`
	PromptCacheHitTokens  int `json:"prompt_cache_hit_tokens"`
	PromptCacheMissTokens int `json:"prompt_cache_miss_tokens"`
	CachedTokens          int `json:"cached_tokens"`
}

func (u openAIChatUsage) cacheRead() int {
	for _, v := range []int{u.PromptTokensDetails.CachedTokens, u.PromptCacheHitTokens, u.CachedTokens} {
		if v != 0 {
			return v
		}
	}
	return 0
}

// usage 把「input 含缓存读、可能含缓存写」换算成「input 只是新读的」。
func (u openAIChatUsage) usage() Usage {
	read := u.cacheRead()
	write := u.PromptTokensDetails.CacheWriteTokens
	return Usage{
		Input:      nonneg(u.PromptTokens - read - write),
		CacheRead:  read,
		CacheWrite: write,
		Output:     u.CompletionTokens,
	}
}

// nonneg 防止厂商的字段不自洽时算出负数（有些代理商就是会）。
func nonneg(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

type openAIChatReply struct {
	Model   string `json:"model"`
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage openAIChatUsage `json:"usage"`
}

func decodeOpenAIChat(raw []byte) (*Response, error) {
	var r openAIChatReply
	if err := decodeJSON(raw, &r); err != nil {
		return nil, err
	}
	if len(r.Choices) == 0 {
		return nil, fmt.Errorf("回应里没有 choices：%s", snippet(raw))
	}
	return &Response{
		Text:      r.Choices[0].Message.Content,
		Model:     r.Model,
		Usage:     r.Usage.usage(),
		ToolCalls: fromChatToolCalls(r.Choices[0].Message.ToolCalls),
	}, nil
}

func fromChatToolCalls(calls []chatToolCall) []ToolCall {
	var out []ToolCall
	for _, c := range calls {
		out = append(out, ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: c.Function.Arguments})
	}
	return out
}

// —— OpenAI Responses ——

type openAIResponsesBody struct {
	Model        string `json:"model"`
	Input        string `json:"input"`
	Instructions string `json:"instructions,omitempty"`
	MaxTokens    int    `json:"max_output_tokens,omitempty"`
	Stream       bool   `json:"stream,omitempty"`
}

func encodeOpenAIResponses(req Request, stream bool) ([]byte, string, error) {
	// 把多轮压成一段文本：Responses 的 input 也接受消息数组，
	// 但那样要处理 input_text / input_image 等块类型，先不做。
	var b strings.Builder
	for i, m := range req.Messages {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(m.Role)
		b.WriteString(": ")
		b.WriteString(m.Text)
	}
	body, err := marshal(openAIResponsesBody{
		Model:        req.Model,
		Input:        b.String(),
		Instructions: req.System,
		MaxTokens:    req.MaxTokens,
		Stream:       stream,
	})
	return body, "/responses", err
}

type openAIResponsesReply struct {
	Model  string `json:"model"`
	Output []struct {
		Type    string `json:"type"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
	Usage struct {
		InputTokens        int `json:"input_tokens"`
		OutputTokens       int `json:"output_tokens"`
		InputTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"input_tokens_details"`
	} `json:"usage"`
}

func decodeOpenAIResponses(raw []byte) (*Response, error) {
	var r openAIResponsesReply
	if err := decodeJSON(raw, &r); err != nil {
		return nil, err
	}
	var text strings.Builder
	for _, item := range r.Output {
		if item.Type != "message" {
			continue
		}
		for _, c := range item.Content {
			if c.Type == "output_text" {
				text.WriteString(c.Text)
			}
		}
	}
	if text.Len() == 0 {
		return nil, fmt.Errorf("回应里没有 output_text：%s", snippet(raw))
	}
	cached := r.Usage.InputTokensDetails.CachedTokens
	return &Response{
		Text:  text.String(),
		Model: r.Model,
		Usage: Usage{
			Input:     nonneg(r.Usage.InputTokens - cached),
			CacheRead: cached,
			Output:    r.Usage.OutputTokens,
		},
	}, nil
}

// —— Anthropic Messages ——

type anthropicBody struct {
	Model       string        `json:"model"`
	MaxTokens   int           `json:"max_tokens"` // 必填
	System      string        `json:"system,omitempty"`
	Messages    []chatMessage `json:"messages"`
	Temperature *float64      `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

func encodeAnthropic(req Request, stream bool) ([]byte, string, error) {
	max := req.MaxTokens
	if max == 0 {
		// 不传会被拒，所以必须给一个；给小的比给大的安全。
		max = 1024
	}
	msgs := make([]chatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		msgs = append(msgs, chatMessage{Role: m.Role, Content: m.Text})
	}
	body, err := marshal(anthropicBody{
		Model:       req.Model,
		MaxTokens:   max,
		System:      req.System,
		Messages:    msgs,
		Temperature: req.Temperature,
		Stream:      stream,
	})
	return body, "/messages", err
}

// anthropicUsage 用指针：流里两帧各只给一半，零值不能当成「清零了」。
type anthropicUsage struct {
	InputTokens              *int `json:"input_tokens"`
	OutputTokens             *int `json:"output_tokens"`
	CacheReadInputTokens     *int `json:"cache_read_input_tokens"`
	CacheCreationInputTokens *int `json:"cache_creation_input_tokens"`
}

// usage：Anthropic 的 input_tokens 本来就不含缓存，直接搬。
type anthropicReply struct {
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage anthropicUsage `json:"usage"`
}

func decodeAnthropic(raw []byte) (*Response, error) {
	var r anthropicReply
	if err := decodeJSON(raw, &r); err != nil {
		return nil, err
	}
	var text strings.Builder
	for _, c := range r.Content {
		if c.Type == "text" {
			text.WriteString(c.Text)
		}
	}
	if text.Len() == 0 {
		return nil, fmt.Errorf("回应里没有 text 块：%s", snippet(raw))
	}
	return &Response{
		Text:  text.String(),
		Model: r.Model,
		Usage: mergeAnthropic(Usage{}, r.Usage),
	}, nil
}

// —— Gemini ——

type geminiBody struct {
	Contents          []geminiContent `json:"contents"`
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	GenerationConfig  *geminiConfig   `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
	// Thought=true 是思考内容：和回答在同一个 parts 数组里，只靠这个字段区分。
	Thought bool `json:"thought,omitempty"`
}

type geminiConfig struct {
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
}

func encodeGemini(req Request, stream bool) ([]byte, string, error) {
	b := geminiBody{}
	if req.System != "" {
		b.SystemInstruction = &geminiContent{Parts: []geminiPart{{Text: req.System}}}
	}
	for _, m := range req.Messages {
		role := m.Role
		if role == "assistant" {
			role = "model" // Gemini 把助手叫 model
		}
		b.Contents = append(b.Contents, geminiContent{
			Role:  role,
			Parts: []geminiPart{{Text: m.Text}},
		})
	}
	if req.MaxTokens != 0 || req.Temperature != nil {
		b.GenerationConfig = &geminiConfig{MaxOutputTokens: req.MaxTokens, Temperature: req.Temperature}
	}
	body, err := marshal(b)
	// 模型名在路径里，不在 body 里。
	path := "/models/" + req.Model + ":generateContent"
	if stream {
		// 流式是另一个动作，而且是 query 参数，不是 body 字段。
		path = "/models/" + req.Model + ":streamGenerateContent?alt=sse"
	}
	return body, path, err
}

type geminiUsage struct {
	PromptTokenCount        int `json:"promptTokenCount"`
	CandidatesTokenCount    int `json:"candidatesTokenCount"`
	ThoughtsTokenCount      int `json:"thoughtsTokenCount"`
	CachedContentTokenCount int `json:"cachedContentTokenCount"`
}

func (u geminiUsage) usage() Usage {
	return Usage{
		Input:     nonneg(u.PromptTokenCount - u.CachedContentTokenCount),
		CacheRead: u.CachedContentTokenCount,
		// 思考按输出计费，但 candidatesTokenCount 不含它（照 PI 的映射）。
		Output: u.CandidatesTokenCount + u.ThoughtsTokenCount,
	}
}

type geminiReply struct {
	ModelVersion string `json:"modelVersion"`
	Candidates   []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata *geminiUsage `json:"usageMetadata"`
}

func decodeGemini(raw []byte) (*Response, error) {
	var r geminiReply
	if err := decodeJSON(raw, &r); err != nil {
		return nil, err
	}
	if len(r.Candidates) == 0 {
		return nil, fmt.Errorf("回应里没有 candidates：%s", snippet(raw))
	}
	var text strings.Builder
	for _, p := range r.Candidates[0].Content.Parts {
		if p.Thought {
			continue
		}
		text.WriteString(p.Text)
	}
	if text.Len() == 0 {
		return nil, fmt.Errorf("回应里没有文本：%s", snippet(raw))
	}
	resp := &Response{Text: text.String(), Model: r.ModelVersion}
	if r.UsageMetadata != nil {
		resp.Usage = r.UsageMetadata.usage()
	}
	return resp, nil
}
