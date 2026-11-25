package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func (d *decoder) gemini(body io.Reader) error {
	return readSSE(body, func(ev sseEvent) error {
		if strings.TrimSpace(ev.Data) == "" {
			return nil
		}
		var chunk geminiReply
		if err := json.Unmarshal([]byte(ev.Data), &chunk); err != nil {
			return fmt.Errorf("cannot decode a frame in the stream: %w (%s)", err, snippet([]byte(ev.Data)))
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
