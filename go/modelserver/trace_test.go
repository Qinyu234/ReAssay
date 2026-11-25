package modelserver_test

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/llm"
	"reassay/modelserver"
)

type modelTraceSpan struct {
	TraceID      string            `json:"traceId"`
	SpanID       string            `json:"spanId"`
	ParentSpanID string            `json:"parentSpanId"`
	Name         string            `json:"name"`
	Kind         string            `json:"kind"`
	Attributes   map[string]string `json:"attributes"`
}

func modelTraceSpans(t *testing.T, root string) []modelTraceSpan {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(root, "traces", "*.jsonl"))
	if err != nil {
		t.Fatalf("find trace file: %v", err)
	}
	spans := make([]modelTraceSpan, 0, 8)
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			t.Fatalf("open trace file: %v", err)
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var span modelTraceSpan
			if err := json.Unmarshal(scanner.Bytes(), &span); err != nil {
				file.Close()
				t.Fatalf("trace line is not valid JSON: %v\n%s", err, scanner.Text())
			}
			spans = append(spans, span)
		}
		if err := scanner.Err(); err != nil {
			file.Close()
			t.Fatalf("read trace file: %v", err)
		}
		file.Close()
	}
	if len(spans) == 0 {
		t.Fatal("no traces")
	}
	return spans
}

func TestChatWritesTraceAndPropagates(t *testing.T) {
	vendor := newFakeVendor(t)
	root := t.TempDir()
	server, err := modelserver.New(modelserver.Config{
		Root:               root,
		ConfigurationsPath: filepath.Join(root, "configurations.json"),
		Client: &llm.Client{
			HTTP: vendor.srv.Client(),
			Key:  func(string) (string, error) { return "test-key", nil },
		},
	})
	if err != nil {
		t.Fatalf("start modelserver: %v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)

	body := chatBody("req-trace", vendor.URL(), "hello", false)
	request, err := http.NewRequest(http.MethodPost, front.URL+"/v1/chat", strings.NewReader(body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+server.Token())
	request.Header.Set("X-ReAssay-Session", "sess-trace")
	response, err := front.Client().Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		response.Body.Close()
		t.Fatalf("read response: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}

	spans := modelTraceSpans(t, root)
	var chat, httpSpan *modelTraceSpan
	for index := range spans {
		switch spans[index].Name {
		case "model.chat":
			chat = &spans[index]
		case "modelserver.http":
			httpSpan = &spans[index]
		}
	}
	if chat == nil || httpSpan == nil {
		t.Fatalf("the trace is missing model.chat or modelserver.http: %+v", spans)
	}
	if chat.TraceID != httpSpan.TraceID || chat.ParentSpanID != httpSpan.SpanID {
		t.Errorf("model.chat (%s,%s,%s) is not under modelserver.http (%s,%s)",
			chat.TraceID, chat.SpanID, chat.ParentSpanID, httpSpan.TraceID, httpSpan.SpanID)
	}
	if httpSpan.ParentSpanID != "" {
		t.Errorf("modelserver.http should be the root, parentSpanId = %q", httpSpan.ParentSpanID)
	}
	if chat.Kind != "SPAN_KIND_SERVER" {
		t.Errorf("model.chat kind = %q", chat.Kind)
	}
	if got := chat.Attributes["gen_ai.provider.name"]; got != vendor.URL() {
		t.Errorf("gen_ai.provider.name = %q, want %q", got, vendor.URL())
	}
	if got := chat.Attributes["gen_ai.request.model"]; got != "fake-1" {
		t.Errorf("gen_ai.request.model = %q, want fake-1", got)
	}
	if got := chat.Attributes["gen_ai.request.stream"]; got != "false" {
		t.Errorf("gen_ai.request.stream = %q, want false", got)
	}
	if got := httpSpan.Attributes["session.id"]; got != "sess-trace" {
		t.Errorf("modelserver.http session.id = %q, want sess-trace", got)
	}
	if got := httpSpan.Attributes["langfuse.session.id"]; got != "sess-trace" {
		t.Errorf("modelserver.http langfuse.session.id = %q, want sess-trace", got)
	}
	if got := chat.Attributes["session.id"]; got != "sess-trace" {
		t.Errorf("model.chat session.id = %q, want sess-trace", got)
	}
	if got := chat.Attributes["langfuse.session.id"]; got != "sess-trace" {
		t.Errorf("model.chat langfuse.session.id = %q, want sess-trace", got)
	}
	if got := chat.Attributes["gen_ai.response.model"]; got != "fake-1" {
		t.Errorf("gen_ai.response.model = %q, want fake-1", got)
	}
	if got := chat.Attributes["gen_ai.usage.input_tokens"]; got != "10" {
		t.Errorf("gen_ai.usage.input_tokens = %q, want 10", got)
	}
	if got := chat.Attributes["gen_ai.usage.output_tokens"]; got != "5" {
		t.Errorf("gen_ai.usage.output_tokens = %q, want 5", got)
	}
	if got := chat.Attributes["gen_ai.usage.reasoning.output_tokens"]; got != "2" {
		t.Errorf("gen_ai.usage.reasoning.output_tokens = %q, want 2", got)
	}

	traceparent := vendor.last().traceparent
	parts := strings.Split(traceparent, "-")
	if len(parts) != 4 || parts[0] != "00" {
		t.Fatalf("upstream traceparent = %q", traceparent)
	}
	if parts[1] != chat.TraceID || parts[2] != chat.SpanID {
		t.Errorf("upstream traceparent = %q, want trace=%s span=%s", traceparent, chat.TraceID, chat.SpanID)
	}
}
