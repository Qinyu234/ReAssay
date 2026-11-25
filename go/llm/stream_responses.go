package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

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
			return fmt.Errorf("cannot decode a frame in the stream: %w (%s)", err, snippet([]byte(ev.Data)))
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
					Input: nonneg(u.InputTokens - cached), CacheRead: cached,
					Output: u.OutputTokens, Reasoning: u.OutputTokensDetails.ReasoningTokens,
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
