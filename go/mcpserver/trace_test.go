package mcpserver_test

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

type traceSpan struct {
	TraceID      string            `json:"traceId"`
	SpanID       string            `json:"spanId"`
	ParentSpanID string            `json:"parentSpanId"`
	Name         string            `json:"name"`
	Kind         string            `json:"kind"`
	Attributes   map[string]string `json:"attributes"`
	Status       struct {
		Code string `json:"code"`
	} `json:"status"`
}

func traceSpans(t *testing.T, root string) []traceSpan {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(root, world.StateDir, "traces", "*.jsonl"))
	if err != nil {
		t.Fatalf("find trace file: %v", err)
	}
	spans := make([]traceSpan, 0, 8)
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			t.Fatalf("open trace file: %v", err)
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var span traceSpan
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

func findSpans(spans []traceSpan, name string) []traceSpan {
	found := make([]traceSpan, 0, 2)
	for _, span := range spans {
		if span.Name == name {
			found = append(found, span)
		}
	}
	return found
}

func lastEvent(t *testing.T, f *fixture, match func(store.Event) bool) store.Event {
	t.Helper()
	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("reload session: %v", err)
	}
	for index := len(session.Events) - 1; index >= 0; index-- {
		if match(session.Events[index]) {
			return session.Events[index]
		}
	}
	t.Fatal("no event matched the criteria")
	return store.Event{}
}

func TestSendWithToolWritesTrace(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "fixed."},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("use bash to change a.txt to two", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}

	spans := traceSpans(t, f.root)
	sends := findSpans(spans, "session.send")
	if len(sends) != 1 {
		t.Fatalf("session.send count %d, want 1: %+v", len(sends), spans)
	}
	sendSpan := sends[0]
	if sendSpan.Kind != "SPAN_KIND_SERVER" {
		t.Errorf("session.send kind = %q", sendSpan.Kind)
	}
	if got := sendSpan.Attributes["session.operation"]; got != "send" {
		t.Errorf("session.operation = %q, want send", got)
	}
	if got := sendSpan.Attributes["session.id"]; got != f.session.ID() {
		t.Errorf("session.id = %q, want %q", got, f.session.ID())
	}
	servers := findSpans(spans, "mcpserver.http")
	if len(servers) != 1 {
		t.Fatalf("mcpserver.http count %d, want 1: %+v", len(servers), spans)
	}
	if servers[0].ParentSpanID != "" {
		t.Errorf("mcpserver.http should be the root, parentSpanId = %q", servers[0].ParentSpanID)
	}
	if sendSpan.TraceID != servers[0].TraceID || sendSpan.ParentSpanID != servers[0].SpanID {
		t.Errorf("session.send (%s,%s,%s) is not under mcpserver.http (%s,%s)",
			sendSpan.TraceID, sendSpan.SpanID, sendSpan.ParentSpanID, servers[0].TraceID, servers[0].SpanID)
	}

	tools := findSpans(spans, "tool.execute")
	if len(tools) != 1 {
		t.Fatalf("tool.execute count %d, want 1: %+v", len(tools), spans)
	}
	toolSpan := tools[0]
	if toolSpan.TraceID != sendSpan.TraceID || toolSpan.ParentSpanID != sendSpan.SpanID {
		t.Errorf("tool.execute (%s,%s,%s) is not under session.send (%s,%s)",
			toolSpan.TraceID, toolSpan.SpanID, toolSpan.ParentSpanID, sendSpan.TraceID, sendSpan.SpanID)
	}

	user := lastEvent(t, f, func(event store.Event) bool { return event.Role == "user" })
	if user.TraceID != sendSpan.TraceID || user.SpanID != sendSpan.SpanID {
		t.Errorf("user message trace=(%s,%s), want session.send (%s,%s)", user.TraceID, user.SpanID, sendSpan.TraceID, sendSpan.SpanID)
	}
	tool := lastEvent(t, f, func(event store.Event) bool { return event.Role == "tool" && event.Operation != nil })
	if tool.Operation == nil {
		t.Fatal("the tool event is missing operation")
	}
	if tool.Operation.TraceID != toolSpan.TraceID || tool.Operation.SpanID != toolSpan.SpanID {
		t.Errorf("operation trace=(%s,%s), want tool.execute (%s,%s)",
			tool.Operation.TraceID, tool.Operation.SpanID, toolSpan.TraceID, toolSpan.SpanID)
	}
	if tool.TraceID != toolSpan.TraceID || tool.SpanID != toolSpan.SpanID {
		t.Errorf("tool event trace=(%s,%s), want tool.execute (%s,%s)", tool.TraceID, tool.SpanID, toolSpan.TraceID, toolSpan.SpanID)
	}
}

func TestAppendWritesSessionSendSpan(t *testing.T) {
	f := newFixture(t)
	body, err := json.Marshal(store.Event{Type: "message", Role: "user", Content: "add one more"})
	if err != nil {
		t.Fatalf("encode event: %v", err)
	}
	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/append", f.server.Token(), strings.NewReader(string(body)))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	var appended store.Event
	decodeJSON(t, raw, &appended)

	spans := traceSpans(t, f.root)
	sends := findSpans(spans, "session.send")
	if len(sends) != 1 {
		t.Fatalf("session.send count %d, want 1: %+v", len(sends), spans)
	}
	span := sends[0]
	if got := span.Attributes["session.operation"]; got != "append" {
		t.Errorf("session.operation = %q, want append", got)
	}
	if got := span.Attributes["session.id"]; got != f.session.ID() {
		t.Errorf("session.id = %q, want %q", got, f.session.ID())
	}
	if appended.TraceID != span.TraceID || appended.SpanID != span.SpanID {
		t.Errorf("append event trace=(%s,%s), want session.send (%s,%s)", appended.TraceID, appended.SpanID, span.TraceID, span.SpanID)
	}
	stored := lastEvent(t, f, func(event store.Event) bool { return event.ID == appended.ID })
	if stored.TraceID != span.TraceID || stored.SpanID != span.SpanID {
		t.Errorf("persisted event trace=(%s,%s), want (%s,%s)", stored.TraceID, stored.SpanID, span.TraceID, span.SpanID)
	}
}
