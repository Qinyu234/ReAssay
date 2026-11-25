package llm

import (
	"context"
	"fmt"
	"io"
	"time"
)

var errStop = fmt.Errorf("stream done")

func streamError(msg string) error { return fmt.Errorf("stream error: %s", msg) }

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
		err = fmt.Errorf("unknown wire %q", v.Wire)
	}
	if err != nil {
		return nil, err
	}
	if d.text.Len() == 0 && len(d.parts) == 0 {
		return nil, fmt.Errorf("the stream ended without receiving any text")
	}
	return &Response{
		Text: d.text.String(), Model: d.model, Usage: d.usage,
		TTFT: d.ttft, ToolCalls: d.toolCalls(),
	}, nil
}
