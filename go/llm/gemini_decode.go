package llm

import (
	"fmt"
	"strings"
)

type geminiReply struct {
	ModelVersion string `json:"modelVersion"`
	Candidates   []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata *geminiUsage `json:"usageMetadata"`
}

func decodeGemini(raw []byte) (*Response, error) {
	var r geminiReply
	if err := decodeJSON(raw, &r); err != nil {
		return nil, err
	}
	if len(r.Candidates) == 0 {
		return nil, fmt.Errorf("response has no candidates: %s", snippet(raw))
	}
	var text strings.Builder
	for _, p := range r.Candidates[0].Content.Parts {
		if p.Thought {
			continue
		}
		text.WriteString(p.Text)
	}
	if text.Len() == 0 {
		return nil, fmt.Errorf("response has no text: %s", snippet(raw))
	}
	resp := &Response{Text: text.String(), Model: r.ModelVersion}
	if r.UsageMetadata != nil {
		resp.Usage = r.UsageMetadata.usage()
	}
	return resp, nil
}
