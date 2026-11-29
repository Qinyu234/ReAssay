package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"reassay/internal/kernel/configuration"
)

const (
	maxResponseBytes = 1 << 20
	dialTimeout      = 10 * time.Second
	tlsTimeout       = 10 * time.Second
	keepAlive        = 30 * time.Second
)

type openAIClient struct {
	endpoint string
	model    string
	apiKey   string
	http     *http.Client
}

func newOpenAIClient(settings configuration.ProviderSettings) (Client, error) {
	if err := validateOpenAISettings(settings); err != nil {
		return nil, err
	}
	key, found := os.LookupEnv(settings.APIKeyEnv)
	if !found || key == "" {
		return nil, &Error{Kind: NotSent, Message: "provider credential is not available"}
	}
	transport := &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout:   dialTimeout,
			KeepAlive: keepAlive,
		}).DialContext,
		TLSHandshakeTimeout: tlsTimeout,
	}
	return &openAIClient{
		endpoint: strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/") + "/chat/completions",
		model:    settings.Model,
		apiKey:   key,
		http:     &http.Client{Transport: transport},
	}, nil
}

func (c *openAIClient) Chat(ctx context.Context, req Request) (Response, error) {
	payload := chatRequest{
		Model:       c.modelFor(req),
		Messages:    mapMessages(req),
		Tools:       mapTools(req.Tools),
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Response{}, &Error{Kind: NotSent, Message: "invalid request payload", Err: err}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return Response{}, &Error{Kind: NotSent, Message: "invalid request", Err: err}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	if req.Traceparent != "" {
		httpReq.Header.Set("traceparent", req.Traceparent)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return Response{}, &Error{Kind: Timeout, Message: "provider request failed", Err: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return Response{}, &Error{Kind: Unavailable, StatusCode: resp.StatusCode, Message: "provider unavailable"}
	}
	if resp.StatusCode >= 400 {
		return Response{}, &Error{Kind: Rejected, StatusCode: resp.StatusCode, Message: "provider rejected request"}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Response{}, &Error{Kind: Protocol, StatusCode: resp.StatusCode, Message: "unexpected provider status"}
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return Response{}, &Error{Kind: Timeout, StatusCode: resp.StatusCode, Message: "provider response read failed", Err: err}
	}
	return decodeChatResponse(raw, resp.StatusCode)
}

func (c *openAIClient) modelFor(req Request) string {
	if req.Model != "" {
		return req.Model
	}
	return c.model
}

func mapMessages(req Request) []chatMessageOut {
	messages := make([]chatMessageOut, 0, len(req.Messages)+1)
	if req.System != "" {
		messages = append(messages, chatMessageOut{Role: string(RoleSystem), Content: req.System})
	}
	for _, message := range req.Messages {
		messages = append(messages, chatMessageOut{
			Role:       string(message.Role),
			Content:    message.Content,
			ToolCallID: message.ToolCallID,
		})
	}
	return messages
}

func mapTools(tools []Tool) []chatToolOut {
	if len(tools) == 0 {
		return nil
	}
	out := make([]chatToolOut, 0, len(tools))
	for _, tool := range tools {
		out = append(out, chatToolOut{
			Type: "function",
			Function: chatFunctionOut{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.Parameters,
			},
		})
	}
	return out
}

func decodeChatResponse(raw []byte, status int) (Response, error) {
	var decoded chatResponse
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return Response{}, &Error{Kind: Protocol, StatusCode: status, Message: "malformed provider response"}
	}
	if len(decoded.Choices) == 0 {
		return Response{}, &Error{Kind: Protocol, StatusCode: status, Message: "provider response has no choices"}
	}
	choice := decoded.Choices[0]
	if choice.Message == nil {
		return Response{}, &Error{Kind: Protocol, StatusCode: status, Message: "provider response has no message"}
	}
	result := Response{
		Content:      choice.Message.Content,
		FinishReason: choice.FinishReason,
	}
	for _, call := range choice.Message.ToolCalls {
		toolCall, ok := mapToolCall(call)
		if !ok {
			return Response{}, &Error{Kind: Protocol, StatusCode: status, Message: "unsupported tool call in provider response"}
		}
		result.ToolCalls = append(result.ToolCalls, toolCall)
	}
	return result, nil
}

func mapToolCall(call chatToolCall) (ToolCall, bool) {
	if call.Type != "" && call.Type != "function" {
		return ToolCall{}, false
	}
	if call.ID == "" || call.Function.Name == "" {
		return ToolCall{}, false
	}
	arguments := ""
	if len(call.Function.Arguments) > 0 {
		if call.Function.Arguments[0] != '"' {
			return ToolCall{}, false
		}
		if err := json.Unmarshal(call.Function.Arguments, &arguments); err != nil {
			return ToolCall{}, false
		}
	}
	return ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: arguments}, true
}

type chatRequest struct {
	Model       string           `json:"model"`
	Messages    []chatMessageOut `json:"messages"`
	Tools       []chatToolOut    `json:"tools,omitempty"`
	Temperature *float64         `json:"temperature,omitempty"`
	MaxTokens   *int             `json:"max_tokens,omitempty"`
}

type chatMessageOut struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"tool_call_id,omitempty"`
}

type chatToolOut struct {
	Type     string          `json:"type"`
	Function chatFunctionOut `json:"function"`
}

type chatFunctionOut struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
}

type chatChoice struct {
	Message      *chatMessageIn `json:"message"`
	FinishReason string         `json:"finish_reason"`
}

type chatMessageIn struct {
	Content   string         `json:"content"`
	ToolCalls []chatToolCall `json:"tool_calls"`
}

type chatToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function chatFunction `json:"function"`
}

type chatFunction struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}
