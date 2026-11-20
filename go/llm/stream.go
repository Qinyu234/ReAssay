package llm

// 流式：四种 wire 都实现。
//
// 形状各不相同，而且流里的差异比整包更大：
//
//	openai-chat       data: {"choices":[{"delta":{"content":"…"}}]}，最后 data: [DONE]
//	anthropic         event: content_block_delta，data: {"delta":{"type":"text_delta","text":"…"}}
//	                  用量分两次给：message_start 给输入，message_delta 给输出
//	gemini            ?alt=sse，每帧是一整个候选对象，用量在 usageMetadata
//	openai-responses  事件名 response.output_text.delta，最后 response.completed
//
// 这几条是照 PI 的实现核对的（@earendil-works/pi-ai 的 api/*.js），不是照文档猜的。

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// errStop 表示流正常结束（openai 的 [DONE]）。
var errStop = fmt.Errorf("stream done")

// streamError 是流里厂商报的错。
func streamError(msg string) error { return fmt.Errorf("流里报错：%s", msg) }

// Stream 发一条消息，边收边把文本片段交给 onDelta。
//
// 返回的 TTFT 是第一个非空片段的到达时间。
// 中途失败就返回错误，不返回半截结果：已经交出去的片段收不回来，
// 但调用方至少不会把半截回答当成一轮记进日志。
func Stream(ctx context.Context, c *Client, req Request, onDelta func(string)) (*Response, error) {
	v, httpReq, err := prepare(ctx, c, req, true)
	if err != nil {
		return nil, err
	}

	resp, err := httpClient(c).Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return nil, fmt.Errorf("%s %s: %s", req.Provider, resp.Status, snippet(raw))
	}

	d := &decoder{start: time.Now(), onDelta: onDelta}
	switch v.Wire {
	case OpenAIChat:
		err = d.openAIChat(resp.Body)
	case Anthropic:
		err = d.anthropic(resp.Body)
	case Gemini:
		err = d.gemini(resp.Body)
	case OpenAIResponses:
		err = d.openAIResponses(resp.Body)
	default:
		err = fmt.Errorf("未知的 wire %q", v.Wire)
	}
	if err != nil {
		return nil, err
	}
	if d.text.Len() == 0 && len(d.parts) == 0 {
		return nil, fmt.Errorf("流结束了但没有收到任何文本")
	}
	return &Response{
		Text:      d.text.String(),
		Model:     d.model,
		Usage:     d.usage,
		TTFT:      d.ttft,
		ToolCalls: d.toolCalls(),
	}, nil
}

// decoder 累积流里读出来的东西。四种 wire 共用同一个出口。
type decoder struct {
	text    strings.Builder
	model   string
	usage   Usage
	start   time.Time
	ttft    time.Duration
	onDelta func(string)
	// 工具调用是**分片**来的：id 和 name 只出现一次，arguments 是逐段追加。
	// 按 index 攒起来，最后一次性交出去。
	parts map[int]*partialCall
}

// partialCall 是一次工具调用在流里的半成品。
type partialCall struct {
	id   string
	name string
	args strings.Builder
}

func (d *decoder) part(index int) *partialCall {
	if d.parts == nil {
		d.parts = map[int]*partialCall{}
	}
	p, ok := d.parts[index]
	if !ok {
		p = &partialCall{}
		d.parts[index] = p
	}
	return p
}

// toolCalls 按 index 顺序把半成品拼成完整的调用。
func (d *decoder) toolCalls() []ToolCall {
	if len(d.parts) == 0 {
		return nil
	}
	out := make([]ToolCall, 0, len(d.parts))
	for i := 0; i < len(d.parts); i++ {
		p, ok := d.parts[i]
		if !ok {
			continue
		}
		out = append(out, ToolCall{ID: p.id, Name: p.name, Arguments: p.args.String()})
	}
	return out
}

func (d *decoder) delta(s string) {
	if s == "" {
		return
	}
	if d.ttft == 0 {
		d.ttft = time.Since(d.start)
	}
	d.text.WriteString(s)
	if d.onDelta != nil {
		d.onDelta(s)
	}
}

// —— openai-chat ——

func (d *decoder) openAIChat(body io.Reader) error {
	err := readSSE(body, func(ev sseEvent) error {
		payload := strings.TrimSpace(ev.Data)
		if payload == "" {
			return nil
		}
		if payload == "[DONE]" {
			return errStop
		}
		var chunk struct {
			Model   string `json:"model"`
			Choices []struct {
				Delta        chatMessage `json:"delta"`
				FinishReason string      `json:"finish_reason"`
			} `json:"choices"`
			Usage *openAIChatUsage `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			return fmt.Errorf("流里有一帧读不出来：%w（%s）", err, snippet([]byte(payload)))
		}
		if chunk.Error != nil {
			return streamError(chunk.Error.Message)
		}
		if chunk.Model != "" {
			d.model = chunk.Model
		}
		if chunk.Usage != nil {
			d.usage = chunk.Usage.usage()
		}
		for _, ch := range chunk.Choices {
			d.delta(ch.Delta.Content)
			for _, tc := range ch.Delta.ToolCalls {
				p := d.part(tc.Index)
				if tc.ID != "" {
					p.id = tc.ID
				}
				if tc.Function.Name != "" {
					p.name = tc.Function.Name
				}
				p.args.WriteString(tc.Function.Arguments)
			}
		}
		return nil
	})
	if err == errStop {
		return nil
	}
	return err
}

// —— anthropic ——

func (d *decoder) anthropic(body io.Reader) error {
	return readSSE(body, func(ev sseEvent) error {
		if strings.TrimSpace(ev.Data) == "" {
			return nil
		}
		var e struct {
			Type    string `json:"type"`
			Message *struct {
				Model string         `json:"model"`
				Usage anthropicUsage `json:"usage"`
			} `json:"message"`
			Delta *struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
			Usage *anthropicUsage `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(ev.Data), &e); err != nil {
			return fmt.Errorf("流里有一帧读不出来：%w（%s）", err, snippet([]byte(ev.Data)))
		}
		if e.Error != nil {
			return streamError(e.Error.Message)
		}
		switch e.Type {
		case "message_start":
			if e.Message != nil {
				d.model = e.Message.Model
				d.usage = mergeAnthropic(d.usage, e.Message.Usage)
			}
		case "content_block_delta":
			if e.Delta != nil && e.Delta.Type == "text_delta" {
				d.delta(e.Delta.Text)
			}
		case "message_delta":
			// 输出在这一帧补上；输入沿用 message_start 的——
			// 有些代理在 message_delta 里不带 input_tokens。
			if e.Usage != nil {
				d.usage = mergeAnthropic(d.usage, *e.Usage)
			}
		}
		return nil
	})
}

// mergeAnthropic 只覆盖给了的字段：两帧各自只讲一半。
func mergeAnthropic(cur Usage, u anthropicUsage) Usage {
	if u.InputTokens != nil {
		cur.Input = *u.InputTokens
	}
	if u.OutputTokens != nil {
		cur.Output = *u.OutputTokens
	}
	if u.CacheReadInputTokens != nil {
		cur.CacheRead = *u.CacheReadInputTokens
	}
	if u.CacheCreationInputTokens != nil {
		cur.CacheWrite = *u.CacheCreationInputTokens
	}
	return cur
}

// —— gemini ——

func (d *decoder) gemini(body io.Reader) error {
	return readSSE(body, func(ev sseEvent) error {
		if strings.TrimSpace(ev.Data) == "" {
			return nil
		}
		var chunk geminiReply
		if err := json.Unmarshal([]byte(ev.Data), &chunk); err != nil {
			return fmt.Errorf("流里有一帧读不出来：%w（%s）", err, snippet([]byte(ev.Data)))
		}
		if chunk.ModelVersion != "" {
			d.model = chunk.ModelVersion
		}
		for _, c := range chunk.Candidates {
			for _, p := range c.Content.Parts {
				if p.Thought {
					continue // 思考内容不收
				}
				d.delta(p.Text)
			}
		}
		if chunk.UsageMetadata != nil {
			d.usage = chunk.UsageMetadata.usage()
		}
		return nil
	})
}

// —— openai-responses ——

func (d *decoder) openAIResponses(body io.Reader) error {
	return readSSE(body, func(ev sseEvent) error {
		if strings.TrimSpace(ev.Data) == "" {
			return nil
		}
		var e struct {
			Type     string `json:"type"`
			Delta    string `json:"delta"`
			Response *struct {
				Model string `json:"model"`
				Usage struct {
					InputTokens        int `json:"input_tokens"`
					OutputTokens       int `json:"output_tokens"`
					InputTokensDetails struct {
						CachedTokens int `json:"cached_tokens"`
					} `json:"input_tokens_details"`
				} `json:"usage"`
			} `json:"response"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(ev.Data), &e); err != nil {
			return fmt.Errorf("流里有一帧读不出来：%w（%s）", err, snippet([]byte(ev.Data)))
		}
		switch e.Type {
		case "response.output_text.delta":
			d.delta(e.Delta)
		case "response.completed":
			if e.Response != nil {
				if e.Response.Model != "" {
					d.model = e.Response.Model
				}
				u := e.Response.Usage
				cached := u.InputTokensDetails.CachedTokens
				d.usage = Usage{
					Input:     u.InputTokens - cached,
					CacheRead: cached,
					Output:    u.OutputTokens,
				}
			}
		case "response.failed", "error":
			if e.Error != nil {
				return streamError(e.Error.Message)
			}
			return streamError("response failed")
		}
		return nil
	})
}
