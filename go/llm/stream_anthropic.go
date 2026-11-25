package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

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
			return fmt.Errorf("cannot decode a frame in the stream: %w (%s)", err, snippet([]byte(ev.Data)))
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
