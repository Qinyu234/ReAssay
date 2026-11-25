package telemetry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func _ra4cba08beAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4cba08beAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
			_, span := recorder.Start(context.Background(),
				fmt.Sprintf("span-%02d", index), trace.SpanKindInternal, attribute.Int("index", index))
			span.End()
		}(i)
	}
	wg.Wait()
	if err := recorder.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	lines := readLines(t, recorder.Path())
	if len(lines) != count {
		t.Fatalf("trace line count = %d, want %d", len(lines), count)
	}
	names := make(map[string]bool)
	for _, line := range lines {
		if !json.Valid(line) {
			t.Fatalf("invalid JSON line: %q", string(line))
		}
		record := decodeLine(t, line)
		names[stringField(t, record, "name")] = true
	}
	if len(names) != count {
		t.Fatalf("distinct span names = %d, want %d", len(names), count)
	}
}
func TestTraceIDsWithoutSpan(t *testing.T) {
	__ractx := &_raa31978eCtx{v0: t}
	defer func() {
		value := recover()
		_raa31978eRecoverReturn(value)
	}()
	defer func() {
		_raa31978eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa31978eCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     *Recorder
	v4     http.Header
	v5     *Recorder
	defers []func()
}

func (__ractx *_raa31978eCtx) _raa31978eStep1() {
	__ractx.v1, __ractx.v2 = TraceIDs(context.Background())
}
func (__ractx *_raa31978eCtx) _raa31978eCond3() bool {
	return __ractx.v1 != "" || __ractx.v2 != ""
}
func (__ractx *_raa31978eCtx) _raa31978eStep5() {
	__ractx.v0.Fatalf("TraceIDs = %q %q, want empty", __ractx.v1, __ractx.v2)
}
func (__ractx *_raa31978eCtx) _raa31978eThen4() {
	__ractx._raa31978eStep5()
}
func (__ractx *_raa31978eCtx) _raa31978eIf2() {
	if __ractx._raa31978eCond3() {
		__ractx._raa31978eThen4()
	}
}
func (__ractx *_raa31978eCtx) _raa31978eStep6() {
	__ractx.v3 = From(context.Background())
}
