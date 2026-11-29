package provider

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"reassay/internal/alt/kernel/configuration"
)

const maxResponseBytes = 8 << 20

type openAIClient struct {
	settings   configuration.ProviderSettings
	resolveKey func(context.Context) (string, error)
	client     *http.Client
}

func NewOpenAI(settings configuration.ProviderSettings, apiKey string) Client {
	return NewOpenAIWithResolver(settings, func(context.Context) (string, error) {
		return apiKey, nil
	})
}

func NewOpenAIWithResolver(settings configuration.ProviderSettings, resolver func(context.Context) (string, error)) Client {
	return &openAIClient{settings: settings, resolveKey: resolver, client: newHTTPClient()}
}

func newHTTPClient() *http.Client {
	transport := &http.Transport{Proxy: nil, DialContext: (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 10 * time.Second, ForceAttemptHTTP2: true}
	return &http.Client{Transport: transport, CheckRedirect: func(request *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("redirect limit")
		}
		if !sameOrigin(request.URL, via[0].URL) {
			return errors.New("cross-origin redirect")
		}
		return nil
	}}
}

func (c *openAIClient) Chat(ctx context.Context, request Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, &Error{Kind: NotSent, Message: "provider request was not sent", Err: err}
	}
	if c.resolveKey == nil {
		return Response{}, &Error{Kind: NotSent, Message: "provider credential is unavailable"}
	}
	endpoint, err := chatEndpoint(c.settings.BaseURL)
	if err != nil {
		return Response{}, &Error{Kind: NotSent, Message: "provider endpoint is invalid", Err: err}
	}
	key, err := c.resolveKey(ctx)
	if err != nil {
		return Response{}, &Error{Kind: NotSent, Message: "provider credential is unavailable", Err: err}
	}
	if key == "" || strings.ContainsAny(key, "\r\n") {
		return Response{}, &Error{Kind: NotSent, Message: "provider credential is invalid"}
	}
	messages := make([]chatMessageOut, 0, len(request.Messages)+1)
	if request.System != "" {
		messages = append(messages, chatMessageOut{Role: "system", Content: request.System})
	}
	for _, message := range request.Messages {
		out := chatMessageOut{Role: string(message.Role), Content: message.Content, ToolCallID: message.ToolCallID}
		for _, call := range message.ToolCalls {
			out.ToolCalls = append(out.ToolCalls, chatToolCall{ID: call.ID, Function: chatFunction{Name: call.Name, Arguments: json.RawMessage(call.Arguments)}})
		}
		messages = append(messages, out)
	}
	body := chatRequest{Model: request.Model, Messages: messages, Temperature: request.Temperature, MaxTokens: request.MaxTokens}
	for _, tool := range request.Tools {
		body.Tools = append(body.Tools, chatToolOut{Type: "function", Function: chatFunctionOut{Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters}})
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return Response{}, &Error{Kind: Protocol, Message: "provider request encoding failed", Err: err}
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return Response{}, &Error{Kind: NotSent, Message: "provider request could not be prepared", Err: err}
	}
	httpRequest.Header.Set("Authorization", "Bearer "+key)
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")
	if request.Traceparent != "" {
		httpRequest.Header.Set("traceparent", request.Traceparent)
	}
	if request.IdempotencyKey != "" {
		httpRequest.Header.Set("Idempotency-Key", request.IdempotencyKey)
	}
	client := c.client
	if client == nil {
		client = newHTTPClient()
	}
	response, err := client.Do(httpRequest)
	if err != nil {
		kind := Timeout
		if isBeforeHandoff(err) || errors.Is(err, context.Canceled) {
			kind = NotSent
		}
		return Response{}, &Error{Kind: kind, Message: "provider delivery could not be confirmed", Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Response{}, &Error{Kind: Rejected, StatusCode: response.StatusCode, Message: "provider rejected the request"}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return Response{}, &Error{Kind: Timeout, Message: "provider response could not be confirmed", Err: err}
	}
	if len(data) > maxResponseBytes {
		return Response{}, &Error{Kind: Protocol, Message: "provider response exceeded the size limit"}
	}
	var decoded chatResponse
	if err := json.Unmarshal(data, &decoded); err != nil || len(decoded.Choices) == 0 || decoded.Choices[0].Message == nil {
		return Response{}, &Error{Kind: Protocol, Message: "provider returned an invalid response"}
	}
	message := decoded.Choices[0].Message
	result := Response{Content: message.Content, FinishReason: decoded.Choices[0].FinishReason}
	for _, call := range message.ToolCalls {
		if call.ID == "" || call.Function.Name == "" {
			return Response{}, &Error{Kind: Protocol, Message: "provider returned an invalid tool call"}
		}
		result.ToolCalls = append(result.ToolCalls, ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: string(call.Function.Arguments)})
	}
	return result, nil
}

func chatEndpoint(base string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("invalid endpoint")
	}
	if strings.EqualFold(parsed.Scheme, "https") {
	} else if strings.EqualFold(parsed.Scheme, "http") && loopback(parsed.Hostname()) {
	} else {
		return "", errors.New("unsafe endpoint")
	}
	if strings.HasSuffix(strings.TrimRight(parsed.Path, "/"), "/chat/completions") {
		parsed.Path = strings.TrimRight(parsed.Path, "/")
	} else {
		parsed.Path = strings.TrimRight(parsed.Path, "/") + "/chat/completions"
	}
	return parsed.String(), nil
}

func loopback(host string) bool {
	if strings.EqualFold(strings.TrimSuffix(host, "."), "localhost") {
		return true
	}
	if index := strings.LastIndex(host, "%"); index >= 0 {
		host = host[:index]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func sameOrigin(left, right *url.URL) bool {
	return strings.EqualFold(left.Scheme, right.Scheme) && strings.EqualFold(left.Hostname(), right.Hostname()) && effectivePort(left) == effectivePort(right)
}

func effectivePort(value *url.URL) string {
	if value.Port() != "" {
		return value.Port()
	}
	if value.Scheme == "https" {
		return "443"
	}
	return "80"
}

func isBeforeHandoff(err error) bool {
	var networkError *net.OpError
	if errors.As(err, &networkError) && (networkError.Op == "dial" || networkError.Op == "resolve") {
		return true
	}
	var dnsError *net.DNSError
	if errors.As(err, &dnsError) {
		return true
	}
	var recordError tls.RecordHeaderError
	if errors.As(err, &recordError) {
		return true
	}
	var authorityError x509.UnknownAuthorityError
	if errors.As(err, &authorityError) {
		return true
	}
	var certificateError x509.CertificateInvalidError
	if errors.As(err, &certificateError) {
		return true
	}
	var hostnameError x509.HostnameError
	return errors.As(err, &hostnameError)
}

type chatRequest struct {
	Model       string           `json:"model"`
	Messages    []chatMessageOut `json:"messages"`
	Tools       []chatToolOut    `json:"tools,omitempty"`
	Temperature *float64         `json:"temperature,omitempty"`
	MaxTokens   *int             `json:"max_tokens,omitempty"`
}

type chatMessageOut struct {
	Role       string         `json:"role"`
	Content    string         `json:"content"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
	ToolCalls  []chatToolCall `json:"tool_calls,omitempty"`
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
	Function chatFunction `json:"function"`
}

type chatFunction struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}
