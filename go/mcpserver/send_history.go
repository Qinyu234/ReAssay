package mcpserver

import (
	"strings"

	"reassay/modelserver"
	"reassay/store"
)

func execHistory(session *store.Session) []modelserver.Message {
	events := session.Events
	out := make([]modelserver.Message, 0, len(events))
	for _, event := range events {
		if event.Type != "message" {
			continue
		}
		switch event.Role {
		case "user":
			if strings.TrimSpace(event.Content) != "" {
				out = append(out, modelserver.Message{Role: "user", Text: event.Content})
			}
		case "assistant":
			if len(event.ToolCalls) > 0 || strings.TrimSpace(event.Content) == "" {
				continue
			}
			out = append(out, modelserver.Message{Role: "assistant", Text: event.Content})
		}
	}
	return out
}

func storeToolCalls(calls []modelserver.ToolCall) []store.ToolCall {
	out := make([]store.ToolCall, 0, len(calls))
	for _, call := range calls {
		out = append(out, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
