package modelserver

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"

	"reassay/llm"
)

type endpointPolicy struct {
	base        *llm.Client
	rules       []endpointRule
	credentials map[string]string
	mu          sync.Mutex
	clients     map[string]*llm.Client
}

func (p *endpointPolicy) bind(provider string) (*llm.Client, string, error) {
	raw := providerEndpoint(provider)
	endpoint, err := canonicalEndpoint(raw)
	if err != nil {
		return nil, "", fail(errUpstream, "invalid provider endpoint: %v", err)
	}
	if !p.allows(endpoint) {
		return nil, "", fail(errInvalid, "provider endpoint %s is not allowlisted", endpoint)
	}
	client, err := p.clientFor(provider, endpoint)
	if err != nil {
		return nil, "", err
	}
	return client, endpoint.String(), nil
}

func providerEndpoint(provider string) string {
	vendor, ok := llm.Vendors[provider]
	if ok {
		return vendor.BaseURL
	}
	return provider
}

func (p *endpointPolicy) allows(endpoint *url.URL) bool {
	if isLoopbackURL(endpoint) {
		return true
	}
	target := strings.TrimRight(endpoint.String(), "/") + "/"
	for _, rule := range p.rules {
		if strings.HasPrefix(target, rule.raw) {
			return true
		}
	}
	return false
}

func (p *endpointPolicy) clientFor(provider string, endpoint *url.URL) (*llm.Client, error) {
	key := endpoint.String()
	p.mu.Lock()
	defer p.mu.Unlock()
	if client, ok := p.clients[key]; ok {
		return client, nil
	}
	secret, err := p.credentialFor(provider, key)
	if err != nil {
		return nil, err
	}
	client := &llm.Client{HTTP: p.httpClientFor(endpoint), Key: func(string) (string, error) { return secret, nil }}
	p.clients[key] = client
	return client, nil
}

func (p *endpointPolicy) credentialFor(provider, endpoint string) (string, error) {
	if secret, ok := p.credentials[endpoint]; ok {
		return secret, nil
	}
	if p.base.Key != nil {
		return p.base.Key(provider)
	}
	env := credentialEnv(provider)
	secret := os.Getenv(env)
	if secret == "" {
		return "", fail(errInvalid, "%s is not set for provider endpoint %s", env, endpoint)
	}
	return secret, nil
}

func credentialEnv(provider string) string {
	vendor, ok := llm.Vendors[provider]
	if ok {
		return vendor.Env
	}
	return "LLM_API_KEY"
}

func sameEndpoint(target *url.URL, endpoint *url.URL) bool {
	if target.Scheme != endpoint.Scheme || !strings.EqualFold(target.Host, endpoint.Host) {
		return false
	}
	prefix := strings.TrimRight(endpoint.Path, "/") + "/"
	return target.Path == strings.TrimRight(endpoint.Path, "/") || strings.HasPrefix(target.Path, prefix)
}

func endpointError(target, endpoint *url.URL, err error) error {
	return wrapFail(errUpstream, err, fmt.Sprintf("redirect to %s is not allowed for %s", target, endpoint.Host))
}
