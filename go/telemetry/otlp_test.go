package telemetry

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type capturedOTLPRequest struct {
	path   string
	header http.Header
	body   []byte
}
type otlpTestPayload struct {
	ResourceSpans []otlpTestResourceSpans `json:"resourceSpans"`
}
type otlpTestResourceSpans struct {
	Resource struct {
		Attributes []otlpTestAttribute `json:"attributes"`
	} `json:"resource"`
	ScopeSpans []struct {
		Scope struct {
			Name string `json:"name"`
		} `json:"scope"`
		Spans []otlpTestSpan `json:"spans"`
	} `json:"scopeSpans"`
}
type otlpTestSpan struct {
	TraceID           string              `json:"traceId"`
	SpanID            string              `json:"spanId"`
	ParentSpanID      string              `json:"parentSpanId"`
	Name              string              `json:"name"`
	Kind              string              `json:"kind"`
	StartTimeUnixNano string              `json:"startTimeUnixNano"`
	EndTimeUnixNano   string              `json:"endTimeUnixNano"`
	Attributes        []otlpTestAttribute `json:"attributes"`
	Status            struct {
		Code string `json:"code"`
	} `json:"status"`
	Events []struct {
		Name         string `json:"name"`
		TimeUnixNano string `json:"timeUnixNano"`
	} `json:"events"`
}
type otlpTestAttribute struct {
	Key   string `json:"key"`
	Value struct {
		StringValue *string  `json:"stringValue"`
		IntValue    *string  `json:"intValue"`
		DoubleValue *float64 `json:"doubleValue"`
		BoolValue   *bool    `json:"boolValue"`
	} `json:"value"`
}

func clearOTLPEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"LANGFUSE_PUBLIC_KEY",
		"LANGFUSE_SECRET_KEY", "LANGFUSE_HOST", "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT",
		"OTEL_EXPORTER_OTLP_ENDPOINT", "OTEL_EXPORTER_OTLP_TRACES_HEADERS",
		"OTEL_EXPORTER_OTLP_HEADERS", "OTEL_EXPORTER_OTLP_TRACES_PROTOCOL", "OTEL_EXPORTER_OTLP_PROTOCOL"} {
		t.Setenv(key, "")
	}
}
func newOTLPCapture(t *testing.T, status int) (*httptest.Server, <-chan capturedOTLPRequest) {
	t.Helper()
	captured := make(chan capturedOTLPRequest, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		captured <- capturedOTLPRequest{path: r.URL.Path, header: r.Header.Clone(), body: raw}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	return server, captured
}
func waitForOTLPRequest(t *testing.T, captured <-chan capturedOTLPRequest) capturedOTLPRequest {
	t.Helper()
	select {
	case request := <-captured:
		return request
	case <-time.After(5 * time.Second):
		t.Fatal("no OTLP request was received")
		return capturedOTLPRequest{}
	}
}
func decodeOTLPPayload(t *testing.T, body []byte) otlpTestPayload {
	t.Helper()
	var payload otlpTestPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("OTLP request body is not valid JSON: %v\n%s", err, string(body))
	}
	return payload
}
