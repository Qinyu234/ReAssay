package modelserver_test

import (
	"bufio"
	"encoding/json"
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
		t.Fatalf("找轨迹文件：%v", err)
	}
	spans := make([]modelTraceSpan, 0, 8)
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			t.Fatalf("打开轨迹文件：%v", err)
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var span modelTraceSpan
			if err := json.Unmarshal(scanner.Bytes(), &span); err != nil {
				file.Close()
				t.Fatalf("轨迹行不是合法 JSON：%v\n%s", err, scanner.Text())
			}
			spans = append(spans, span)
		}
		if err := scanner.Err(); err != nil {
			file.Close()
			t.Fatalf("读轨迹文件：%v", err)
		}
		file.Close()
	}
	if len(spans) == 0 {
		t.Fatal("没有轨迹")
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
		t.Fatalf("起 modelserver：%v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	front := httptest.NewServer(server.Handler())
	t.Cleanup(front.Close)

	response, raw := post(t, front, server.Token(), chatBody("req-trace", vendor.URL(), "你好", false))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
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
		t.Fatalf("轨迹里缺 model.chat 或 modelserver.http：%+v", spans)
	}
	if chat.TraceID != httpSpan.TraceID || chat.ParentSpanID != httpSpan.SpanID {
		t.Errorf("model.chat (%s,%s,%s) 不在 modelserver.http (%s,%s) 下面",
			chat.TraceID, chat.SpanID, chat.ParentSpanID, httpSpan.TraceID, httpSpan.SpanID)
	}
	if httpSpan.ParentSpanID != "" {
		t.Errorf("modelserver.http 应该是根，parentSpanId = %q", httpSpan.ParentSpanID)
	}
	if chat.Kind != "SPAN_KIND_SERVER" {
		t.Errorf("model.chat kind = %q", chat.Kind)
	}
	if got := chat.Attributes["gen_ai.provider.name"]; got != vendor.URL() {
		t.Errorf("gen_ai.provider.name = %q，想要 %q", got, vendor.URL())
	}
	if got := chat.Attributes["gen_ai.request.model"]; got != "fake-1" {
		t.Errorf("gen_ai.request.model = %q，想要 fake-1", got)
	}
	if got := chat.Attributes["gen_ai.request.stream"]; got != "false" {
		t.Errorf("gen_ai.request.stream = %q，想要 false", got)
	}

	traceparent := vendor.last().traceparent
	parts := strings.Split(traceparent, "-")
	if len(parts) != 4 || parts[0] != "00" {
		t.Fatalf("上游 traceparent = %q", traceparent)
	}
	if parts[1] != chat.TraceID || parts[2] != chat.SpanID {
		t.Errorf("上游 traceparent = %q，想要 trace=%s span=%s", traceparent, chat.TraceID, chat.SpanID)
	}
}
