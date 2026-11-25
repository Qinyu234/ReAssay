package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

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
			return fmt.Errorf("cannot decode a frame in the stream: %w (%s)", err, snippet([]byte(payload)))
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
