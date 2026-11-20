package llm

import (
	"fmt"

	"strings"
)

// 四种 wire 的编解码。这是整个包里唯一必须逐字段对着文档写的地方。

// encode 返回请求体和路径。stream 只有 openai-chat 认，其余忽略。
func encode(w Wire, req Request, stream bool) (body []byte, path string, err error) {
	switch w {
	case OpenAIChat:
		return encodeOpenAIChat(req, stream)
	case OpenAIResponses:
		return encodeOpenAIResponses(req)
	case Anthropic:
		return encodeAnthropic(req)
	case Gemini:
		return encodeGemini(req)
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

// openAIChatBody 也用于所有「OpenAI 兼容」的厂商（DeepSeek、Kimi、Qwen、聚合商）。
type openAIChatBody struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature *float64      `json:"temperature,omitempty"`
	// 流式只在 openai-chat 上实现：这是唯一一把 key 就能实测的形状，
	// 另外三种写完没法验，就不写。
	Stream        bool           `json:"stream,omitempty"`
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

type streamOptions struct {
	// 不加这个，最后一帧里没有 usage，token 数就只能靠估算。
	IncludeUsage bool `json:"include_usage"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func encodeOpenAIChat(req Request, stream bool) ([]byte, string, error) {
	msgs := make([]chatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, chatMessage{Role: m.Role, Content: m.Text})
	}
	b := openAIChatBody{
		Model:       req.Model,
		Messages:    msgs,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
	}
	if stream {
		b.Stream = true
		b.StreamOptions = &streamOptions{IncludeUsage: true}
	}
	body, err := marshal(b)
	return body, "/chat/completions", err
}

// openAIChatUsage 是三家「OpenAI 兼容」的用量字段并集。
//
// DeepSeek 不用 prompt_tokens_details：它在 usage 顶层另给两个字段。
// 只认前者的话，DeepSeek 的命中会永远显示 0——「看着没命中」和「真没命中」
// 分不开，这是最坏的一种错。
type openAIChatUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
	PromptCacheHitTokens  int `json:"prompt_cache_hit_tokens"`
	PromptCacheMissTokens int `json:"prompt_cache_miss_tokens"`
}

func (u openAIChatUsage) cached() int {
	if u.PromptCacheHitTokens > u.PromptTokensDetails.CachedTokens {
		return u.PromptCacheHitTokens
	}
	return u.PromptTokensDetails.CachedTokens
}

// usage 把「input 含缓存」换算成「input 不含缓存」。
func (u openAIChatUsage) usage() Usage {
	cached := u.cached()
	return Usage{Input: u.PromptTokens - cached, CacheRead: cached, Output: u.CompletionTokens}
}

type openAIChatReply struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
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
		Text:  r.Choices[0].Message.Content,
		Model: r.Model,
		// OpenAI 的 prompt_tokens 含缓存命中，减掉才是「新读的输入」。
		Usage: r.Usage.usage(),
	}, nil
}

// —— OpenAI Responses ——

type openAIResponsesBody struct {
	Model        string `json:"model"`
	Input        string `json:"input"`
	Instructions string `json:"instructions,omitempty"`
	MaxTokens    int    `json:"max_output_tokens,omitempty"`
}

func encodeOpenAIResponses(req Request) ([]byte, string, error) {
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
			Input:     r.Usage.InputTokens - cached,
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
}

func encodeAnthropic(req Request) ([]byte, string, error) {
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
	})
	return body, "/messages", err
}

type anthropicReply struct {
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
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
		// Anthropic 的 input_tokens 本来就不含缓存部分，直接用。
		Usage: Usage{
			Input:     r.Usage.InputTokens,
			CacheRead: r.Usage.CacheReadInputTokens,
			Output:    r.Usage.OutputTokens,
		},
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
}

type geminiConfig struct {
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	Temperature     *float64 `json:"temperature,omitempty"`
}

func encodeGemini(req Request) ([]byte, string, error) {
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
	return body, "/models/" + req.Model + ":generateContent", err
}

type geminiReply struct {
	Model      string `json:"modelVersion"`
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount        int `json:"promptTokenCount"`
		CandidatesTokenCount    int `json:"candidatesTokenCount"`
		CachedContentTokenCount int `json:"cachedContentTokenCount"`
	} `json:"usageMetadata"`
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
		text.WriteString(p.Text)
	}
	if text.Len() == 0 {
		return nil, fmt.Errorf("回应里没有文本：%s", snippet(raw))
	}
	cached := r.UsageMetadata.CachedContentTokenCount
	return &Response{
		Text:  text.String(),
		Model: r.Model,
		// promptTokenCount 含缓存命中部分。
		Usage: Usage{
			Input:     r.UsageMetadata.PromptTokenCount - cached,
			CacheRead: cached,
			Output:    r.UsageMetadata.CandidatesTokenCount,
		},
	}, nil
}
