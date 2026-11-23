package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

func encode(w Wire, req Request, stream bool) (body []byte, path string, err error) {
	if len(req.Tools) > 0 && w != OpenAIChat {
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

type openAIChatBody struct {
	Model         string         `json:"model"`
	Messages      []chatMessage  `json:"messages"`
	MaxTokens     int            `json:"max_tokens,omitempty"`
	Temperature   *float64       `json:"temperature,omitempty"`
	Tools         []chatTool     `json:"tools,omitempty"`
	Stream        bool           `json:"stream,omitempty"`
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type chatMessage struct {
	Role       string         `json:"role"`
	Content    string         `json:"content"`
	ToolCalls  []chatToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

type chatToolCall struct {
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

type openAIChatUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens     int `json:"cached_tokens"`
		CacheWriteTokens int `json:"cache_write_tokens"`
	} `json:"prompt_tokens_details"`
	PromptCacheHitTokens    int `json:"prompt_cache_hit_tokens"`
	PromptCacheMissTokens   int `json:"prompt_cache_miss_tokens"`
	CachedTokens            int `json:"cached_tokens"`
	CompletionTokensDetails struct {
		ReasoningTokens int `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

func (u openAIChatUsage) cacheRead() int {
	for _, v := range []int{u.PromptTokensDetails.CachedTokens, u.PromptCacheHitTokens, u.CachedTokens} {
		if v != 0 {
			return v
		}
	}
	return 0
}

func (u openAIChatUsage) usage() Usage {
	read := u.cacheRead()
	write := u.PromptTokensDetails.CacheWriteTokens
	return Usage{
		Input:      nonneg(u.PromptTokens - read - write),
		CacheRead:  read,
		CacheWrite: write,
		Output:     u.CompletionTokens,
		Reasoning:  u.CompletionTokensDetails.ReasoningTokens,
	}
}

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

type openAIResponsesBody struct {
	Model        string `json:"model"`
	Input        string `json:"input"`
	Instructions string `json:"instructions,omitempty"`
	MaxTokens    int    `json:"max_output_tokens,omitempty"`
	Stream       bool   `json:"stream,omitempty"`
}

func encodeOpenAIResponses(req Request, stream bool) ([]byte, string, error) {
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
		OutputTokensDetails struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"output_tokens_details"`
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
			Reasoning: r.Usage.OutputTokensDetails.ReasoningTokens,
		},
	}, nil
}

type anthropicBody struct {
	Model       string        `json:"model"`
	MaxTokens   int           `json:"max_tokens"`
	System      string        `json:"system,omitempty"`
	Messages    []chatMessage `json:"messages"`
	Temperature *float64      `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

func encodeAnthropic(req Request, stream bool) ([]byte, string, error) {
	max := req.MaxTokens
	if max == 0 {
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

type anthropicUsage struct {
	InputTokens              *int `json:"input_tokens"`
	OutputTokens             *int `json:"output_tokens"`
	CacheReadInputTokens     *int `json:"cache_read_input_tokens"`
	CacheCreationInputTokens *int `json:"cache_creation_input_tokens"`
}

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
	Text    string `json:"text"`
	Thought bool   `json:"thought,omitempty"`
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
			role = "model"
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
	path := "/models/" + req.Model + ":generateContent"
	if stream {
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
		Output:    u.CandidatesTokenCount + u.ThoughtsTokenCount,
		Reasoning: u.ThoughtsTokenCount,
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
