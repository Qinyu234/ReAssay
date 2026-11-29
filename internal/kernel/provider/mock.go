package provider

import (
	"context"
	"unicode/utf8"
)

const mockContentLimit = 4 << 10

type mockClient struct{}

func (m *mockClient) Chat(ctx context.Context, req Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, &Error{Kind: Timeout, Message: "cancelled", Err: err}
	}
	content := mockPrefix + lastUserOrToolContent(req.Messages)
	return Response{Content: boundUTF8(content, mockContentLimit)}, nil
}

const mockPrefix = "mock: "

func lastUserOrToolContent(messages []Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == RoleUser || messages[i].Role == RoleTool {
			return messages[i].Content
		}
	}
	return ""
}

func boundUTF8(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}
