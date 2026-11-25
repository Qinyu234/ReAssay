package llm

func encodeGemini(req Request, stream bool) ([]byte, string, error) {
	b := geminiBody{}
	if req.System != "" {
		b.SystemInstruction = &geminiContent{Parts: []geminiPart{{Text: req.System}}}
	}
	for _, m := range req.Messages {
		role := m.Role
		if role == "assistant" {
			role = "model"
		}
		b.Contents = append(b.Contents, geminiContent{
			Role: role, Parts: []geminiPart{{Text: m.Text}},
		})
	}
	if req.MaxTokens != 0 || req.Temperature != nil {
		b.GenerationConfig = &geminiConfig{MaxOutputTokens: req.MaxTokens, Temperature: req.Temperature}
	}
	body, err := marshal(b)
	path := "/models/" + req.Model + ":generateContent"
	if stream {
		path = "/models/" + req.Model + ":streamGenerateContent?alt=sse"
	}
	return body, path, err
}
