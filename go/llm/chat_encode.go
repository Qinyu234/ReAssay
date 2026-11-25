package llm

func toChatMessage(m Message) chatMessage {
	cm := chatMessage{Role: m.Role, Content: m.Text, ToolCallID: m.ToolCallID}
	for _, tc := range m.ToolCalls {
		var c chatToolCall
		c.ID = tc.ID
		c.Type = "function"
		c.Function.Name = tc.Name
		c.Function.Arguments = tc.Arguments
		cm.ToolCalls = append(cm.ToolCalls, c)
	}
	return cm
}

func encodeOpenAIChat(req Request, stream bool) ([]byte, string, error) {
	msgs := make([]chatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, toChatMessage(m))
	}
	b := openAIChatBody{
		Model: req.Model, Messages: msgs, MaxTokens: req.MaxTokens, Temperature: req.Temperature,
	}
	for _, t := range req.Tools {
		var ct chatTool
		ct.Type = "function"
		ct.Function.Name = t.Name
		ct.Function.Description = t.Description
		ct.Function.Parameters = t.Parameters
		b.Tools = append(b.Tools, ct)
	}
	if stream {
		b.Stream = true
		b.StreamOptions = &streamOptions{IncludeUsage: true}
	}
	body, err := marshal(b)
	return body, "/chat/completions", err
}
