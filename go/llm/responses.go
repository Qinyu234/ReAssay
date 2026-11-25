package llm

import (
	"fmt"
	"strings"
)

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
		Model: req.Model, Input: b.String(), Instructions: req.System,
		MaxTokens: req.MaxTokens, Stream: stream,
	})
	return body, "/responses", err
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
		return nil, fmt.Errorf("response has no output_text: %s", snippet(raw))
	}
	cached := r.Usage.InputTokensDetails.CachedTokens
	return &Response{
		Text: text.String(), Model: r.Model,
		Usage: Usage{
			Input: nonneg(r.Usage.InputTokens - cached), CacheRead: cached,
			Output: r.Usage.OutputTokens, Reasoning: r.Usage.OutputTokensDetails.ReasoningTokens,
		},
	}, nil
}
