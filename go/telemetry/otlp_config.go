package telemetry

import (
	"net/http"
	"time"
)

const (
	defaultLangfuseHost = "https://cloud.langfuse.com"
	langfuseTracesPath  = "/api/public/otel/v1/traces"
	otlpTracesPath      = "/v1/traces"
	langfuseVersion     = "4"
	remoteTimeout       = 5 * time.Second
	maxRemoteErrorBody  = 4 << 10
	maxRemoteErrorChars = 400
)

type otlpConfig struct {
	endpoint string
	headers  http.Header
	disabled string
}

type remoteExporter struct {
	recorder *Recorder
	endpoint string
	headers  http.Header
	client   *http.Client
}
