package modelserver

import (
	"net"
	"net/url"
	"strings"

	"reassay/llm"
)

type endpointRule struct {
	raw      string
	loopback bool
}

func newEndpointPolicy(cfg Config) (*endpointPolicy, error) {
	rules, err := parseEndpointRules(cfg.ProviderEndpoints)
	if err != nil {
		return nil, err
	}
	credentials, err := parseEndpointCredentials(cfg.ProviderCredentials)
	if err != nil {
		return nil, err
	}
	return &endpointPolicy{
		base: defaultClient(cfg.Client), rules: rules, credentials: credentials,
		clients: map[string]*llm.Client{},
	}, nil
}

func parseEndpointRules(values []string) ([]endpointRule, error) {
	rules := make([]endpointRule, 0, len(values))
	for _, value := range values {
		rule, err := parseEndpointRule(value)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func parseEndpointCredentials(values map[string]string) (map[string]string, error) {
	credentials := map[string]string{}
	for endpoint, secret := range values {
		rule, err := parseEndpointRule(endpoint)
		if err != nil {
			return nil, err
		}
		if secret == "" {
			return nil, fail(errInvalid, "credential for %s must not be empty", rule.raw)
		}
		credentials[rule.raw] = secret
	}
	return credentials, nil
}

func parseEndpointRule(value string) (endpointRule, error) {
	endpoint, err := canonicalEndpoint(value)
	if err != nil {
		return endpointRule{}, err
	}
	return endpointRule{raw: endpoint.String(), loopback: isLoopbackURL(endpoint)}, nil
}

func canonicalEndpoint(value string) (*url.URL, error) {
	endpoint, err := url.Parse(strings.TrimSpace(value))
	if err != nil {
		return nil, fail(errInvalid, "invalid provider endpoint: %v", err)
	}
	if !validEndpointURL(endpoint) {
		return nil, fail(errInvalid, "provider endpoint must be an absolute HTTP(S) URL")
	}
	endpoint.Host = strings.ToLower(endpoint.Host)
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/"
	endpoint.RawPath = ""
	return endpoint, nil
}

func validEndpointURL(endpoint *url.URL) bool {
	checks := []bool{
		endpoint.Scheme == "http" || endpoint.Scheme == "https",
		endpoint.Hostname() != "", endpoint.User == nil,
		endpoint.RawQuery == "", endpoint.Fragment == "",
	}
	for _, valid := range checks {
		if !valid {
			return false
		}
	}
	return true
}

func isLoopbackURL(endpoint *url.URL) bool {
	ip := net.ParseIP(endpoint.Hostname())
	if ip != nil {
		return ip.IsLoopback()
	}
	return strings.EqualFold(endpoint.Hostname(), "localhost")
}
