package llm

import (
	"fmt"
	"strings"
)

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
		Model: req.Model, MaxTokens: max, System: req.System,
		Messages: msgs, Temperature: req.Temperature, Stream: stream,
	})
	return body, "/messages", err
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
		return nil, fmt.Errorf("response has no text block: %s", snippet(raw))
	}
	return &Response{
		Text: text.String(), Model: r.Model, Usage: mergeAnthropic(Usage{}, r.Usage),
	}, nil
}
