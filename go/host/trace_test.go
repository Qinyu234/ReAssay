package host

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"testing"
)

type traceLine struct {
	Raw          string            `json:"-"`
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

func readTrace(t *testing.T, path string) []traceLine {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("打开轨迹文件: %v", err)
	}
	defer file.Close()
	lines := make([]traceLine, 0, 4)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var line traceLine
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			t.Fatalf("轨迹行不是合法 JSON: %v\n%s", err, scanner.Text())
		}
		line.Raw = scanner.Text()
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("读轨迹文件: %v", err)
	}
	return lines
}

func TestFileSaveWritesTrace(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()
	rec := saveFile(t, handler, "new.txt", "hello\n", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d，想要 200：%s", rec.Code, rec.Body.String())
	}
	var got fileSaveResponse
	decodeJSON(t, rec, &got)
	if got.TraceID == "" || got.SpanID == "" {
		t.Fatalf("回执缺 trace_id/span_id：%+v", got)
	}

	lines := readTrace(t, server.recorder.Path())
	if len(lines) == 0 {
		t.Fatal("轨迹文件是空的")
	}
	var httpSpan traceLine
	for _, line := range lines {
		if line.Name == "host.http" {
			httpSpan = line
		}
	}
	if httpSpan.Name != "host.http" {
		t.Fatalf("轨迹里没有 host.http：%+v", lines)
	}
	if httpSpan.ParentSpanID != "" {
		t.Errorf("host.http 应该是根，parentSpanId = %q", httpSpan.ParentSpanID)
	}
	if httpSpan.TraceID != got.TraceID || httpSpan.SpanID != got.SpanID {
		t.Errorf("回执 trace=(%s,%s)，host.http=(%s,%s)", got.TraceID, got.SpanID, httpSpan.TraceID, httpSpan.SpanID)
	}
	t.Logf("轨迹文件：%s\n%s", server.recorder.Path(), httpSpan.Raw)

	tail, ok, err := server.k.Chain().Tail()
	if err != nil || !ok {
		t.Fatalf("读链尾: %v，ok = %v", err, ok)
	}
	if tail.TraceID != got.TraceID || tail.SpanID != got.SpanID {
		t.Errorf("链尾 trace=(%s,%s)，想要 (%s,%s)", tail.TraceID, tail.SpanID, got.TraceID, got.SpanID)
	}
}
