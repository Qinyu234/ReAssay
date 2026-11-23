package telemetry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func readLines(t *testing.T, path string) [][]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取轨迹文件 %s: %v", path, err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return nil
	}
	parts := strings.Split(text, "\n")
	lines := make([][]byte, 0, len(parts))
	for _, part := range parts {
		lines = append(lines, []byte(part))
	}
	return lines
}

func decodeLine(t *testing.T, line []byte) map[string]any {
	t.Helper()
	var record map[string]any
	if err := json.Unmarshal(line, &record); err != nil {
		t.Fatalf("解析轨迹行 %q: %v", string(line), err)
	}
	return record
}

func field(t *testing.T, record map[string]any, key string) any {
	t.Helper()
	value, ok := record[key]
	if !ok {
		t.Fatalf("缺少字段 %s: %v", key, record)
	}
	return value
}

func stringField(t *testing.T, record map[string]any, key string) string {
	t.Helper()
	value, ok := field(t, record, key).(string)
	if !ok {
		t.Fatalf("字段 %s 不是字符串: %v", key, record[key])
	}
	return value
}

func attributes(t *testing.T, record map[string]any) map[string]any {
	t.Helper()
	value, ok := record["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("attributes 不是对象: %v", record["attributes"])
	}
	return value
}

func attributeValue(t *testing.T, record map[string]any, key string) string {
	t.Helper()
	value, ok := attributes(t, record)[key].(string)
	if !ok {
		t.Fatalf("属性 %s 不是字符串: %v", key, attributes(t, record)[key])
	}
	return value
}

func statusCode(t *testing.T, record map[string]any) string {
	t.Helper()
	status, ok := record["status"].(map[string]any)
	if !ok {
		t.Fatalf("status 不是对象: %v", record["status"])
	}
	code, ok := status["code"].(string)
	if !ok {
		t.Fatalf("status.code 不是字符串: %v", status["code"])
	}
	return code
}

func recordsByName(t *testing.T, path string) map[string]map[string]any {
	t.Helper()
	out := make(map[string]map[string]any)
	for _, line := range readLines(t, path) {
		record := decodeLine(t, line)
		out[stringField(t, record, "name")] = record
	}
	return out
}

func TestOpenWritesRootSpan(t *testing.T) {
	dir := t.TempDir()
	recorder, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	path := recorder.Path()
	if got, want := filepath.Dir(path), filepath.Join(dir, "traces"); got != want {
		t.Fatalf("Path 目录 = %q, want %q", got, want)
	}
	base := filepath.Base(path)
	if !strings.HasSuffix(base, ".jsonl") {
		t.Fatalf("Path 后缀 = %q, want .jsonl", base)
	}
	parts := strings.Split(strings.TrimSuffix(base, ".jsonl"), "-")
	if len(parts) != 2 {
		t.Fatalf("Path 文件名 = %q, want <pid>-<startUnixNano>.jsonl", base)
	}
	for _, part := range parts {
		if _, err := strconv.ParseInt(part, 10, 64); err != nil {
			t.Fatalf("Path 文件名片段 %q 非法: %v", part, err)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("轨迹文件不存在: %v", err)
	}

	ctx, span := recorder.Start(context.Background(), "root", trace.SpanKindServer,
		attribute.String("http.route", "/x"),
		attribute.Int64("http.status_code", 201),
		attribute.Bool("ok", true),
	)
	if From(ctx) != recorder {
		t.Fatalf("From(ctx) 没有返回当前 recorder")
	}
	traceID, spanID := TraceIDs(ctx)
	if traceID == "" || spanID == "" {
		t.Fatalf("TraceIDs 为空: %q %q", traceID, spanID)
	}
	span.SetStatus(codes.Ok, "")
	span.AddEvent("cache.hit")
	span.End()

	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	lines := readLines(t, recorder.Path())
	if len(lines) != 1 {
		t.Fatalf("轨迹行数 = %d, want 1", len(lines))
	}
	record := decodeLine(t, lines[0])
	if got := stringField(t, record, "traceId"); got != traceID {
		t.Fatalf("traceId = %q, want %q", got, traceID)
	}
	if got := stringField(t, record, "spanId"); got != spanID {
		t.Fatalf("spanId = %q, want %q", got, spanID)
	}
	if _, ok := record["parentSpanId"]; ok {
		t.Fatalf("根 span 不应带 parentSpanId: %v", record["parentSpanId"])
	}
	if got := stringField(t, record, "name"); got != "root" {
		t.Fatalf("name = %q, want root", got)
	}
	if got := stringField(t, record, "kind"); got != "SPAN_KIND_SERVER" {
		t.Fatalf("kind = %q, want SPAN_KIND_SERVER", got)
	}
	start, err := strconv.ParseInt(stringField(t, record, "startTimeUnixNano"), 10, 64)
	if err != nil || start <= 0 {
		t.Fatalf("startTimeUnixNano 非法: %v %v", record["startTimeUnixNano"], err)
	}
	end, err := strconv.ParseInt(stringField(t, record, "endTimeUnixNano"), 10, 64)
	if err != nil || end < start {
		t.Fatalf("endTimeUnixNano 非法: %v %v", record["endTimeUnixNano"], err)
	}
	if got := attributeValue(t, record, "http.route"); got != "/x" {
		t.Fatalf("http.route = %q, want /x", got)
	}
	if got := attributeValue(t, record, "http.status_code"); got != "201" {
		t.Fatalf("http.status_code = %q, want 201", got)
	}
	if got := attributeValue(t, record, "ok"); got != "true" {
		t.Fatalf("ok = %q, want true", got)
	}
	if got := statusCode(t, record); got != "STATUS_CODE_OK" {
		t.Fatalf("status.code = %q, want STATUS_CODE_OK", got)
	}
	events, ok := record["events"].([]any)
	if !ok || len(events) != 1 {
		t.Fatalf("events 非法: %v", record["events"])
	}
	event, ok := events[0].(map[string]any)
	if !ok {
		t.Fatalf("event 非法: %v", events[0])
	}
	if got := stringField(t, event, "name"); got != "cache.hit" {
		t.Fatalf("event.name = %q, want cache.hit", got)
	}
	if _, err := strconv.ParseInt(stringField(t, event, "timeUnixNano"), 10, 64); err != nil {
		t.Fatalf("event.timeUnixNano 非法: %v", event["timeUnixNano"])
	}
}

func TestParentChildSpans(t *testing.T) {
	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx, root := recorder.Start(context.Background(), "root", trace.SpanKindServer)
	rootTraceID, rootSpanID := TraceIDs(ctx)
	childCtx, child := recorder.Start(ctx, "child", trace.SpanKindClient)
	childTraceID, childSpanID := TraceIDs(childCtx)
	if childTraceID != rootTraceID {
		t.Fatalf("child traceId = %q, want %q", childTraceID, rootTraceID)
	}
	child.SetStatus(codes.Error, "boom")
	child.End()
	root.End()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	records := recordsByName(t, recorder.Path())
	if len(records) != 2 {
		t.Fatalf("span 数量 = %d, want 2", len(records))
	}
	rootRecord := records["root"]
	childRecord := records["child"]
	if got := stringField(t, childRecord, "traceId"); got != rootTraceID {
		t.Fatalf("child traceId = %q, want %q", got, rootTraceID)
	}
	if got := stringField(t, childRecord, "parentSpanId"); got != rootSpanID {
		t.Fatalf("child parentSpanId = %q, want %q", got, rootSpanID)
	}
	if got := stringField(t, childRecord, "spanId"); got != childSpanID {
		t.Fatalf("child spanId = %q, want %q", got, childSpanID)
	}
	if _, ok := rootRecord["parentSpanId"]; ok {
		t.Fatalf("根 span 不应带 parentSpanId")
	}
	if got := statusCode(t, childRecord); got != "STATUS_CODE_ERROR" {
		t.Fatalf("child status.code = %q, want STATUS_CODE_ERROR", got)
	}
}

func TestW3CRoundTrip(t *testing.T) {
	recorderA, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open A: %v", err)
	}
	recorderB, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open B: %v", err)
	}

	serverB := httptest.NewServer(recorderB.Middleware("b", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))

	done := make(chan struct{})
	serverA := httptest.NewServer(recorderA.Middleware("a", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, clientSpan := recorderA.Start(r.Context(), "call-b", trace.SpanKindClient)
		defer func() {
			clientSpan.End()
			close(done)
		}()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, serverB.URL+"/hello", nil)
		if err != nil {
			t.Errorf("构造请求: %v", err)
			return
		}
		recorderA.Inject(ctx, req.Header)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Errorf("请求 B: %v", err)
			return
		}
		if err := resp.Body.Close(); err != nil {
			t.Errorf("关闭响应体: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	})))

	resp, err := http.Get(serverA.URL + "/")
	if err != nil {
		t.Fatalf("请求 A: %v", err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatalf("关闭响应体: %v", err)
	}
	<-done
	serverA.Close()
	serverB.Close()
	if err := recorderA.Close(); err != nil {
		t.Fatalf("Close A: %v", err)
	}
	if err := recorderB.Close(); err != nil {
		t.Fatalf("Close B: %v", err)
	}

	recordsA := recordsByName(t, recorderA.Path())
	recordsB := recordsByName(t, recorderB.Path())
	clientRecord, ok := recordsA["call-b"]
	if !ok {
		t.Fatalf("A 缺少 call-b span: %v", recordsA)
	}
	serverRecord, ok := recordsB["b.http"]
	if !ok {
		t.Fatalf("B 缺少 b.http span: %v", recordsB)
	}
	clientTraceID := stringField(t, clientRecord, "traceId")
	clientSpanID := stringField(t, clientRecord, "spanId")
	if got := stringField(t, serverRecord, "traceId"); got != clientTraceID {
		t.Fatalf("B traceId = %q, want %q", got, clientTraceID)
	}
	if got := stringField(t, serverRecord, "parentSpanId"); got != clientSpanID {
		t.Fatalf("B parentSpanId = %q, want %q", got, clientSpanID)
	}
	for _, record := range recordsA {
		if got := stringField(t, record, "traceId"); got != clientTraceID {
			t.Fatalf("A 中 span %q 的 traceId = %q, want %q", record["name"], got, clientTraceID)
		}
	}
	if len(recordsA) != 2 || len(recordsB) != 1 {
		t.Fatalf("span 数量 A=%d B=%d, want 2/1", len(recordsA), len(recordsB))
	}
}

func TestConcurrentSpans(t *testing.T) {
	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	const count = 32
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			_, span := recorder.Start(context.Background(), fmt.Sprintf("span-%02d", index), trace.SpanKindInternal,
				attribute.Int("index", index),
			)
			span.End()
		}(i)
	}
	wg.Wait()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	lines := readLines(t, recorder.Path())
	if len(lines) != count {
		t.Fatalf("轨迹行数 = %d, want %d", len(lines), count)
	}
	names := make(map[string]bool)
	for _, line := range lines {
		if !json.Valid(line) {
			t.Fatalf("非法 JSON 行: %q", string(line))
		}
		record := decodeLine(t, line)
		names[stringField(t, record, "name")] = true
	}
	if len(names) != count {
		t.Fatalf("distinct span 名称 = %d, want %d", len(names), count)
	}
}

func TestTraceIDsWithoutSpan(t *testing.T) {
	traceID, spanID := TraceIDs(context.Background())
	if traceID != "" || spanID != "" {
		t.Fatalf("TraceIDs = %q %q, want empty", traceID, spanID)
	}
	recorder := From(context.Background())
	if recorder == nil {
		t.Fatalf("From 返回 nil")
	}
	header := http.Header{}
	recorder.Inject(context.Background(), header)
	if len(header) != 0 {
		t.Fatalf("空上下文写入 header: %v", header)
	}
	var nilRecorder *Recorder
	nilRecorder.Inject(context.Background(), header)
	recorder.Inject(context.Background(), nil)
	recorder.Inject(nil, header)
}

func TestMiddlewareInvalidTraceparent(t *testing.T) {
	recorder, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	handler := recorder.Middleware("bad", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/broken", nil)
	req.Header.Set("traceparent", "00-not-a-trace-id-not-a-span-id-01")
	recorderResponse := httptest.NewRecorder()
	handler.ServeHTTP(recorderResponse, req)
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	lines := readLines(t, recorder.Path())
	if len(lines) != 1 {
		t.Fatalf("轨迹行数 = %d, want 1", len(lines))
	}
	record := decodeLine(t, lines[0])
	if _, ok := record["parentSpanId"]; ok {
		t.Fatalf("非法 traceparent 不应产生父 span: %v", record["parentSpanId"])
	}
	if got := stringField(t, record, "name"); got != "bad.http" {
		t.Fatalf("name = %q, want bad.http", got)
	}
	if got := stringField(t, record, "kind"); got != "SPAN_KIND_SERVER" {
		t.Fatalf("kind = %q, want SPAN_KIND_SERVER", got)
	}
	if stringField(t, record, "traceId") == "" || stringField(t, record, "spanId") == "" {
		t.Fatalf("缺少有效 ID: %v", record)
	}
	if got := attributeValue(t, record, "http.request.method"); got != http.MethodGet {
		t.Fatalf("http.request.method = %q, want GET", got)
	}
	if got := attributeValue(t, record, "url.path"); got != "/broken" {
		t.Fatalf("url.path = %q, want /broken", got)
	}
	if got := attributeValue(t, record, "reassay.component"); got != "bad" {
		t.Fatalf("reassay.component = %q, want bad", got)
	}
}
