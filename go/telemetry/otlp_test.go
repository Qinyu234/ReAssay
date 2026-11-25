package telemetry

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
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
	for _, key := range []string{
		"LANGFUSE_PUBLIC_KEY",
		"LANGFUSE_SECRET_KEY",
		"LANGFUSE_HOST",
		"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT",
		"OTEL_EXPORTER_OTLP_ENDPOINT",
		"OTEL_EXPORTER_OTLP_TRACES_HEADERS",
		"OTEL_EXPORTER_OTLP_HEADERS",
		"OTEL_EXPORTER_OTLP_TRACES_PROTOCOL",
		"OTEL_EXPORTER_OTLP_PROTOCOL",
	} {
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

func otlpTestSpans(t *testing.T, payload otlpTestPayload) map[string]otlpTestSpan {
	t.Helper()
	if len(payload.ResourceSpans) != 1 {
		t.Fatalf("resourceSpans count = %d, want 1", len(payload.ResourceSpans))
	}
	resource := payload.ResourceSpans[0]
	if len(resource.ScopeSpans) != 1 {
		t.Fatalf("scopeSpans count = %d, want 1", len(resource.ScopeSpans))
	}
	if resource.ScopeSpans[0].Scope.Name != tracerName {
		t.Fatalf("scope.name = %q, want %q", resource.ScopeSpans[0].Scope.Name, tracerName)
	}
	out := make(map[string]otlpTestSpan, len(resource.ScopeSpans[0].Spans))
	for _, span := range resource.ScopeSpans[0].Spans {
		out[span.Name] = span
	}
	return out
}

func findOTLPAttribute(t *testing.T, span otlpTestSpan, key string) otlpTestAttribute {
	t.Helper()
	for _, attr := range span.Attributes {
		if attr.Key == key {
			return attr
		}
	}
	t.Fatalf("span %q is missing attribute %q: %+v", span.Name, key, span.Attributes)
	return otlpTestAttribute{}
}

func otlpAttributeText(t *testing.T, span otlpTestSpan, key string) string {
	t.Helper()
	attr := findOTLPAttribute(t, span, key)
	switch {
	case attr.Value.StringValue != nil:
		return *attr.Value.StringValue
	case attr.Value.IntValue != nil:
		return *attr.Value.IntValue
	case attr.Value.BoolValue != nil:
		return strconv.FormatBool(*attr.Value.BoolValue)
	case attr.Value.DoubleValue != nil:
		return strconv.FormatFloat(*attr.Value.DoubleValue, 'g', -1, 64)
	default:
		t.Fatalf("attribute %q has no value", key)
		return ""
	}
}

func TestLangfuseOTLPExport(t *testing.T) {
	clearOTLPEnv(t)
	server, captured := newOTLPCapture(t, http.StatusOK)
	t.Setenv("LANGFUSE_PUBLIC_KEY", "pk-lf-test")
	t.Setenv("LANGFUSE_SECRET_KEY", "sk-lf-test")
	t.Setenv("LANGFUSE_HOST", server.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "https://ignored.example/v1/traces")

	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got, want := recorder.RemoteEndpoint(), server.URL+langfuseTracesPath; got != want {
		t.Fatalf("RemoteEndpoint = %q, want %q", got, want)
	}
	if got := recorder.RemoteDisabled(); got != "" {
		t.Fatalf("RemoteDisabled = %q, want empty", got)
	}

	parentCtx, parent := recorder.Start(context.Background(), "session.send", trace.SpanKindServer,
		attribute.String("session.id", "sess-42"),
	)
	_, child := recorder.Start(parentCtx, "model.chat", trace.SpanKindServer,
		attribute.String("gen_ai.request.model", "claude-sonnet-4"),
		attribute.Int("http.status_code", 200),
		attribute.Int("gen_ai.usage.input_tokens", 10),
		attribute.Int("gen_ai.usage.output_tokens", 5),
		attribute.Int("gen_ai.usage.cache_read.input_tokens", 3),
		attribute.Int("gen_ai.usage.cache_creation.input_tokens", 2),
		attribute.Int("gen_ai.usage.reasoning.output_tokens", 1),
	)
	child.SetStatus(codes.Ok, "")
	child.AddEvent("cache.hit")
	child.End()
	parent.End()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	local := recordsByName(t, recorder.Path())
	if len(local) != 2 {
		t.Fatalf("local JSONL line count = %d, want 2", len(local))
	}
	if got := attributeValue(t, local["session.send"], "session.id"); got != "sess-42" {
		t.Fatalf("local session.id = %q, want sess-42", got)
	}

	request := waitForOTLPRequest(t, captured)
	if request.path != "/api/public/otel/v1/traces" {
		t.Fatalf("request path = %q, want /api/public/otel/v1/traces", request.path)
	}
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("pk-lf-test:sk-lf-test"))
	if got := request.header.Get("Authorization"); got != wantAuth {
		t.Fatalf("Authorization = %q, want %q", got, wantAuth)
	}
	if got := request.header.Get("x-langfuse-ingestion-version"); got != "4" {
		t.Fatalf("x-langfuse-ingestion-version = %q, want 4", got)
	}
	if got := request.header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}

	payload := decodeOTLPPayload(t, request.body)
	if got := otlpAttributeText(t, otlpTestSpan{
		Name:       "resource",
		Attributes: payload.ResourceSpans[0].Resource.Attributes,
	}, "service.name"); got != "reassay" {
		t.Fatalf("service.name = %q, want reassay", got)
	}
	spans := otlpTestSpans(t, payload)
	if len(spans) != 2 {
		t.Fatalf("OTLP span count = %d, want 2", len(spans))
	}
	send, ok := spans["session.send"]
	if !ok {
		t.Fatalf("OTLP is missing session.send: %+v", spans)
	}
	chat, ok := spans["model.chat"]
	if !ok {
		t.Fatalf("OTLP is missing model.chat: %+v", spans)
	}
	if send.TraceID == "" || send.SpanID == "" || chat.TraceID != send.TraceID || chat.ParentSpanID != send.SpanID {
		t.Fatalf("parent/child relationship is wrong: send=%+v chat=%+v", send, chat)
	}
	if send.Kind != "SPAN_KIND_SERVER" || chat.Kind != "SPAN_KIND_SERVER" {
		t.Fatalf("kind = %q/%q, want SPAN_KIND_SERVER", send.Kind, chat.Kind)
	}
	if got := otlpAttributeText(t, send, "langfuse.session.id"); got != "sess-42" {
		t.Fatalf("session.send langfuse.session.id = %q, want sess-42", got)
	}
	if got := otlpAttributeText(t, send, "langfuse.trace.name"); got != "session.send" {
		t.Fatalf("langfuse.trace.name = %q, want session.send", got)
	}
	if got := otlpAttributeText(t, send, "langfuse.observation.type"); got != "span" {
		t.Fatalf("session.send langfuse.observation.type = %q, want span", got)
	}
	if got := otlpAttributeText(t, chat, "langfuse.observation.type"); got != "generation" {
		t.Fatalf("model.chat langfuse.observation.type = %q, want generation", got)
	}
	if got := otlpAttributeText(t, chat, "gen_ai.operation.name"); got != "chat" {
		t.Fatalf("gen_ai.operation.name = %q, want chat", got)
	}
	if got := otlpAttributeText(t, chat, "gen_ai.response.model"); got != "claude-sonnet-4" {
		t.Fatalf("gen_ai.response.model = %q, want claude-sonnet-4", got)
	}
	statusAttr := findOTLPAttribute(t, chat, "http.status_code")
	if statusAttr.Value.IntValue == nil || *statusAttr.Value.IntValue != "200" {
		t.Fatalf("http.status_code should be intValue 200: %+v", statusAttr.Value)
	}
	var usage map[string]int
	if err := json.Unmarshal([]byte(otlpAttributeText(t, chat, "langfuse.observation.usage_details")), &usage); err != nil {
		t.Fatalf("usage_details is not valid JSON: %v", err)
	}
	wantUsage := map[string]int{
		"input": 10, "output": 5, "total": 15,
		"cache_read_input_tokens": 3, "cache_creation_input_tokens": 2,
	}
	for key, want := range wantUsage {
		if usage[key] != want {
			t.Fatalf("usage_details[%s] = %d, want %d: %v", key, usage[key], want, usage)
		}
	}
	if _, ok := usage["reasoning"]; ok {
		t.Fatalf("usage_details should not contain reasoning: %v", usage)
	}
	if chat.Status.Code != "STATUS_CODE_OK" {
		t.Fatalf("model.chat status = %q, want STATUS_CODE_OK", chat.Status.Code)
	}
	if len(chat.Events) != 1 || chat.Events[0].Name != "cache.hit" {
		t.Fatalf("model.chat events = %+v", chat.Events)
	}
	if chat.StartTimeUnixNano == "" || chat.EndTimeUnixNano == "" {
		t.Fatalf("time fields are empty: %+v", chat)
	}
}

func TestGenericOTLPExport(t *testing.T) {
	clearOTLPEnv(t)
	server, captured := newOTLPCapture(t, http.StatusOK)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL+"/collector")

	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got, want := recorder.RemoteEndpoint(), server.URL+"/collector/v1/traces"; got != want {
		t.Fatalf("RemoteEndpoint = %q, want %q", got, want)
	}
	_, span := recorder.Start(context.Background(), "tool.execute", trace.SpanKindInternal,
		attribute.String("reassay.session_id", "sess-tool"),
		attribute.String("tool.name", "bash"),
		attribute.String("tool.call_id", "call-1"),
	)
	span.End()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	request := waitForOTLPRequest(t, captured)
	if request.path != "/collector/v1/traces" {
		t.Fatalf("request path = %q, want /collector/v1/traces", request.path)
	}
	if got := request.header.Get("Authorization"); got != "" {
		t.Fatalf("generic OTLP should not carry Authorization: %q", got)
	}
	if got := request.header.Get("x-langfuse-ingestion-version"); got != "" {
		t.Fatalf("generic OTLP should not carry Langfuse headers: %q", got)
	}
	spans := otlpTestSpans(t, decodeOTLPPayload(t, request.body))
	tool, ok := spans["tool.execute"]
	if !ok {
		t.Fatalf("OTLP is missing tool.execute: %+v", spans)
	}
	if got := otlpAttributeText(t, tool, "langfuse.observation.type"); got != "tool" {
		t.Fatalf("tool langfuse.observation.type = %q, want tool", got)
	}
	if got := otlpAttributeText(t, tool, "session.id"); got != "sess-tool" {
		t.Fatalf("tool session.id = %q, want sess-tool", got)
	}
	if got := otlpAttributeText(t, tool, "langfuse.session.id"); got != "sess-tool" {
		t.Fatalf("tool langfuse.session.id = %q, want sess-tool", got)
	}
	if got := otlpAttributeText(t, tool, "langfuse.observation.input"); got != `{"tool":"bash"}` {
		t.Fatalf("langfuse.observation.input = %q", got)
	}
	if local := recordsByName(t, recorder.Path()); len(local) != 1 {
		t.Fatalf("local JSONL line count = %d, want 1", len(local))
	}
}

func TestRemoteFailureKeepsLocalTrace(t *testing.T) {
	clearOTLPEnv(t)
	server, captured := newOTLPCapture(t, http.StatusServiceUnavailable)
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", server.URL)

	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	_, span := recorder.Start(context.Background(), "model.chat", trace.SpanKindServer)
	span.End()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close should not fail because the remote failed: %v", err)
	}
	_ = waitForOTLPRequest(t, captured)

	if recorder.LastError() == "" || !strings.Contains(recorder.LastError(), "503") {
		t.Fatalf("LastError = %q, want it to contain 503", recorder.LastError())
	}
	local := recordsByName(t, recorder.Path())
	if len(local) != 1 {
		t.Fatalf("local JSONL line count = %d, want 1", len(local))
	}
	if _, ok := local["model.chat"]; !ok {
		t.Fatalf("local output is missing model.chat: %+v", local)
	}
}

func TestGRPCDisablesRemoteButKeepsLocal(t *testing.T) {
	clearOTLPEnv(t)
	server, captured := newOTLPCapture(t, http.StatusOK)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "grpc")

	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if got := recorder.RemoteEndpoint(); got != "" {
		t.Fatalf("RemoteEndpoint under grpc = %q, want empty", got)
	}
	if got := recorder.RemoteDisabled(); !strings.Contains(got, "grpc") {
		t.Fatalf("RemoteDisabled = %q, want it to mention grpc", got)
	}
	_, span := recorder.Start(context.Background(), "session.send", trace.SpanKindServer)
	span.End()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if local := recordsByName(t, recorder.Path()); len(local) != 1 {
		t.Fatalf("local JSONL line count = %d, want 1", len(local))
	}
	select {
	case request := <-captured:
		t.Fatalf("a grpc configuration should not send OTLP requests: %+v", request)
	default:
	}
}

func TestResolveOTLPConfig(t *testing.T) {
	langfuseAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("pk:sk"))
	tests := []struct {
		name     string
		env      map[string]string
		endpoint string
		disabled string
		headers  map[string]string
	}{
		{
			name: "langfuse takes precedence over generic OTLP",
			env: map[string]string{
				"LANGFUSE_PUBLIC_KEY":                "pk",
				"LANGFUSE_SECRET_KEY":                "sk",
				"LANGFUSE_HOST":                      "https://lf.example/",
				"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "https://collector.example/v1/traces",
			},
			endpoint: "https://lf.example/api/public/otel/v1/traces",
			headers:  map[string]string{"Authorization": langfuseAuth, "x-langfuse-ingestion-version": "4"},
		},
		{
			name: "langfuse default host",
			env: map[string]string{
				"LANGFUSE_PUBLIC_KEY": "pk",
				"LANGFUSE_SECRET_KEY": "sk",
			},
			endpoint: "https://cloud.langfuse.com/api/public/otel/v1/traces",
			headers:  map[string]string{"Authorization": langfuseAuth},
		},
		{
			name: "traces endpoint takes precedence over the generic endpoint",
			env: map[string]string{
				"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "http://traces.example:4318",
				"OTEL_EXPORTER_OTLP_ENDPOINT":        "http://generic.example:4318",
			},
			endpoint: "http://traces.example:4318/v1/traces",
		},
		{
			name: "a complete endpoint does not get the path appended again",
			env: map[string]string{
				"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318/v1/traces/",
			},
			endpoint: "http://collector.example:4318/v1/traces",
		},
		{
			name: "headers are parsed and traces headers take precedence",
			env: map[string]string{
				"OTEL_EXPORTER_OTLP_ENDPOINT":       "http://collector.example:4318",
				"OTEL_EXPORTER_OTLP_TRACES_HEADERS": "x-api-key=abc, x-team=blue",
				"OTEL_EXPORTER_OTLP_HEADERS":        "x-api-key=def,x-other=no",
			},
			endpoint: "http://collector.example:4318/v1/traces",
			headers:  map[string]string{"x-api-key": "abc", "x-team": "blue"},
		},
		{
			name: "an empty Authorization does not override Langfuse",
			env: map[string]string{
				"LANGFUSE_PUBLIC_KEY":               "pk",
				"LANGFUSE_SECRET_KEY":               "sk",
				"OTEL_EXPORTER_OTLP_TRACES_HEADERS": "Authorization=,x-extra=1",
			},
			endpoint: "https://cloud.langfuse.com/api/public/otel/v1/traces",
			headers:  map[string]string{"Authorization": langfuseAuth, "x-extra": "1"},
		},
		{
			name:     "no configuration means no remote",
			env:      map[string]string{},
			endpoint: "",
		},
		{
			name: "grpc degrades with a stated reason",
			env: map[string]string{
				"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318",
				"OTEL_EXPORTER_OTLP_PROTOCOL": "grpc",
			},
			endpoint: "",
			disabled: "grpc",
		},
		{
			name: "http/protobuf does not pretend to be JSON",
			env: map[string]string{
				"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318",
				"OTEL_EXPORTER_OTLP_PROTOCOL": "http/protobuf",
			},
			endpoint: "",
			disabled: "http/protobuf",
		},
		{
			name: "an invalid endpoint reports a reason",
			env: map[string]string{
				"OTEL_EXPORTER_OTLP_ENDPOINT": "not-a-url",
			},
			endpoint: "",
			disabled: "URL",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := resolveOTLPConfig(func(key string) string { return tt.env[key] })
			if cfg.endpoint != tt.endpoint {
				t.Fatalf("endpoint = %q, want %q", cfg.endpoint, tt.endpoint)
			}
			if tt.disabled != "" {
				if !strings.Contains(cfg.disabled, tt.disabled) {
					t.Fatalf("disabled = %q, want it to contain %q", cfg.disabled, tt.disabled)
				}
			} else if cfg.disabled != "" {
				t.Fatalf("disabled = %q, want empty", cfg.disabled)
			}
			for key, want := range tt.headers {
				if got := cfg.headers.Get(key); got != want {
					t.Fatalf("header %s = %q, want %q", key, got, want)
				}
			}
		})
	}
}
