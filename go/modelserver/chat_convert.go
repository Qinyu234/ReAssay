package modelserver

import "reassay/llm"

func toLLM(messages []Message) []llm.Message {
	out := make([]llm.Message, 0, len(messages))
	for _, message := range messages {
		item := llm.Message{Role: message.Role, Text: message.Text, ToolCallID: message.ToolCallID}
		for _, call := range message.ToolCalls {
			item.ToolCalls = append(item.ToolCalls, llm.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
		}
		out = append(out, item)
	}
	return out
}

func fromLLMTools(calls []llm.ToolCall) []ToolCall {
	out := make([]ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return out
}

func toLLMTools(tools []Tool) []llm.Tool {
	out := make([]llm.Tool, 0, len(tools))
	for _, tool := range tools {
		out = append(out, llm.Tool{Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters})
	}
	return out
}
