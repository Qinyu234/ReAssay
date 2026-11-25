package telemetry

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func resolveOTLPConfig(getenv func(string) string) otlpConfig {
	if getenv == nil {
		getenv = os.Getenv
	}
	headers := make(http.Header)
	endpoint := resolveOTLPEndpoint(getenv, headers)
	if endpoint == "" {
		return otlpConfig{}
	}
	headerSpec := strings.TrimSpace(getenv("OTEL_EXPORTER_OTLP_TRACES_HEADERS"))
	if headerSpec == "" {
		headerSpec = strings.TrimSpace(getenv("OTEL_EXPORTER_OTLP_HEADERS"))
	}
	applyHeaderSpec(headers, headerSpec)
	protocol := strings.TrimSpace(getenv("OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"))
	if protocol == "" {
		protocol = strings.TrimSpace(getenv("OTEL_EXPORTER_OTLP_PROTOCOL"))
	}
	if protocol != "" {
		switch strings.ToLower(protocol) {
		case "http/json":
		case "grpc":
			return otlpConfig{disabled: "OTLP protocol grpc is not supported: only OTLP/HTTP JSON is implemented"}
		default:
			return otlpConfig{disabled: fmt.Sprintf("OTLP protocol %q is not supported: only OTLP/HTTP JSON is implemented", protocol)}
		}
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return otlpConfig{disabled: "OTLP endpoint is not a valid HTTP(S) URL"}
	}
	return otlpConfig{endpoint: endpoint, headers: headers}
}

func resolveOTLPEndpoint(getenv func(string) string, headers http.Header) string {
	publicKey := strings.TrimSpace(getenv("LANGFUSE_PUBLIC_KEY"))
	secretKey := strings.TrimSpace(getenv("LANGFUSE_SECRET_KEY"))
	if publicKey != "" && secretKey != "" {
		host := strings.TrimSpace(getenv("LANGFUSE_HOST"))
		if host == "" {
			host = defaultLangfuseHost
		}
		auth := base64.StdEncoding.EncodeToString([]byte(publicKey + ":" + secretKey))
		headers.Set("Authorization", "Basic "+auth)
		headers.Set("x-langfuse-ingestion-version", langfuseVersion)
		return langfuseEndpoint(host)
	}
	endpoint := strings.TrimSpace(getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"))
	if endpoint == "" {
		endpoint = strings.TrimSpace(getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	}
	if endpoint != "" {
		endpoint = otlpEndpoint(endpoint)
	}
	return endpoint
}

func langfuseEndpoint(host string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(host), "/")
	if strings.HasSuffix(trimmed, langfuseTracesPath) {
		return trimmed
	}
	return trimmed + langfuseTracesPath
}

func otlpEndpoint(raw string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if strings.HasSuffix(trimmed, otlpTracesPath) {
		return trimmed
	}
	return trimmed + otlpTracesPath
}

func applyHeaderSpec(headers http.Header, raw string) {
	if headers == nil || strings.TrimSpace(raw) == "" {
		return
	}
	for _, pair := range strings.Split(raw, ",") {
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || value == "" {
			continue
		}
		headers.Set(key, value)
	}
}
