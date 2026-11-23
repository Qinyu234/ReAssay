package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

var errStop = fmt.Errorf("stream done")

func streamError(msg string) error { return fmt.Errorf("流里报错：%s", msg) }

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

type decoder struct {
	text    strings.Builder
	model   string
	usage   Usage
	start   time.Time
	ttft    time.Duration
	onDelta func(string)
	parts   map[int]*partialCall
}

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
			if e.Usage != nil {
				d.usage = mergeAnthropic(d.usage, *e.Usage)
			}
		}
		return nil
	})
}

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
					continue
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
					OutputTokensDetails struct {
						ReasoningTokens int `json:"reasoning_tokens"`
					} `json:"output_tokens_details"`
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
					Input:     nonneg(u.InputTokens - cached),
					CacheRead: cached,
					Output:    u.OutputTokens,
					Reasoning: u.OutputTokensDetails.ReasoningTokens,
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
