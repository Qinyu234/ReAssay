package provider

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"reassay/internal/kernel/configuration"
)

func NewMock() Client {
	return &mockClient{}
}

type fixedMockClient struct {
	response string
}

func (m *fixedMockClient) Chat(ctx context.Context, request Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, &Error{Kind: Timeout, Message: "cancelled", Err: err}
	}
	return Response{Content: boundUTF8(m.response, mockContentLimit)}, nil
}

func NewMockResponse(response string) Client {
	return &fixedMockClient{response: response}
}

func IsNotSent(err error) bool {
	var providerError *Error
	if errors.As(err, &providerError) {
		return providerError.Kind == NotSent
	}
	return false
}

func NewOpenAI(settings configuration.ProviderSettings, apiKey string) Client {
	if validateOpenAISettings(settings) != nil || apiKey == "" {
		return nil
	}
	return &openAIClient{
		endpoint: strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/") + "/chat/completions",
		model:    settings.Model,
		apiKey:   apiKey,
		http:     NewHTTPClient(),
	}
}

func NewHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	return &http.Client{Transport: transport, Timeout: 120 * time.Second}
}

func Loopback(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
