package llm

import "fmt"

type openAIChatReply struct {
	Model   string `json:"model"`
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage openAIChatUsage `json:"usage"`
}

func decodeOpenAIChat(raw []byte) (*Response, error) {
	var r openAIChatReply
	if err := decodeJSON(raw, &r); err != nil {
		return nil, err
	}
	if len(r.Choices) == 0 {
		return nil, fmt.Errorf("response has no choices: %s", snippet(raw))
	}
	return &Response{
		Text: r.Choices[0].Message.Content, Model: r.Model, Usage: r.Usage.usage(),
		ToolCalls: fromChatToolCalls(r.Choices[0].Message.ToolCalls),
	}, nil
}

func fromChatToolCalls(calls []chatToolCall) []ToolCall {
	var out []ToolCall
	for _, c := range calls {
		out = append(out, ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: c.Function.Arguments})
	}
	return out
}
