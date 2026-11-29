package provider

import (
	"math"
	"net"
	"net/url"
	"strings"

	"reassay/internal/kernel/configuration"
)

const (
	providerMock    = "mock"
	providerOpenAI  = "openai"
	maxTemperature  = 2.0
	maxTokensLimit  = 1000000
	maxEnvNameBytes = 128
)

type Factory struct{}

func NewFactory() *Factory {
	return &Factory{}
}

func (f *Factory) New(settings configuration.ProviderSettings) (Client, error) {
	switch settings.Provider {
	case providerMock:
		return &mockClient{}, nil
	case providerOpenAI:
		return newOpenAIClient(settings)
	default:
		return nil, &Error{Kind: NotSent, Message: "unsupported provider"}
	}
}

func validateOpenAISettings(settings configuration.ProviderSettings) error {
	if strings.TrimSpace(settings.Model) == "" {
		return &Error{Kind: NotSent, Message: "openai provider requires a model"}
	}
	baseURL := strings.TrimSpace(settings.BaseURL)
	if baseURL == "" {
		return &Error{Kind: NotSent, Message: "openai provider requires a base URL"}
	}
	if err := validateEndpoint(baseURL); err != nil {
		return err
	}
	if !validEnvName(settings.APIKeyEnv) {
		return &Error{Kind: NotSent, Message: "invalid credential environment name"}
	}
	if settings.Temperature != nil {
		value := *settings.Temperature
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > maxTemperature {
			return &Error{Kind: NotSent, Message: "invalid temperature setting"}
		}
	}
	if settings.MaxTokens != nil && (*settings.MaxTokens < 1 || *settings.MaxTokens > maxTokensLimit) {
		return &Error{Kind: NotSent, Message: "invalid max_tokens setting"}
	}
	return nil
}

func validateEndpoint(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return &Error{Kind: NotSent, Message: "base URL must be absolute and without credentials"}
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" || parsed.ForceQuery || strings.ContainsAny(raw, "?#") {
		return &Error{Kind: NotSent, Message: "base URL must not contain a query or fragment"}
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "https" {
		return nil
	}
	if scheme == "http" && loopbackHost(parsed.Hostname()) {
		return nil
	}
	return &Error{Kind: NotSent, Message: "base URL must use https or loopback http"}
}

func loopbackHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func validEnvName(name string) bool {
	if name == "" || len(name) > maxEnvNameBytes {
		return false
	}
	if name[0] < 'A' || name[0] > 'Z' {
		return false
	}
	for i := 1; i < len(name); i++ {
		char := name[i]
		if !(char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '_') {
			return false
		}
	}
	return true
}
