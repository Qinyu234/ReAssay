package provider

import (
	"context"
	"strings"
)

type mockClient struct {
	response string
}

func NewMock() Client {
	return &mockClient{}
}

func NewMockResponse(response string) Client {
	return &mockClient{response: response}
}

func (m *mockClient) Chat(ctx context.Context, request Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, &Error{Kind: Timeout, Message: "provider request was cancelled", Err: err}
	}
	if m.response != "" {
		return Response{Content: m.response, FinishReason: "stop"}, nil
	}
	last := ""
	for index := len(request.Messages) - 1; index >= 0; index-- {
		if request.Messages[index].Role == RoleUser {
			last = request.Messages[index].Content
			break
		}
	}
	return Response{Content: "mock response: " + strings.TrimSpace(last), FinishReason: "stop"}, nil
}
