package telemetry

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func attributes(t *testing.T, record map[string]any) map[string]any {
	t.Helper()
	value, ok := record["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("attributes is not an object: %v", record["attributes"])
	}
	return value
}
func attributeValue(t *testing.T, record map[string]any, key string) string {
	t.Helper()
	value, ok := attributes(t, record)[key].(string)
	if !ok {
		t.Fatalf("attribute %s is not a string: %v", key, attributes(t, record)[key])
	}
	return value
}
func statusCode(t *testing.T, record map[string]any) string {
	t.Helper()
	status, ok := record["status"].(map[string]any)
	if !ok {
		t.Fatalf("status is not an object: %v", record["status"])
	}
	code, ok := status["code"].(string)
	if !ok {
		t.Fatalf("status.code is not a string: %v", status["code"])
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
	__ractx := &_ra6dec83bcCtx{v0: t}
	defer func() {
		value := recover()
		_ra6dec83bcRecoverReturn(value)
	}()
	defer func() {
		_ra6dec83bcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6dec83bcCtx struct {
	v0     *testing.T
	v1     string
	v2     *Recorder
	v3     error
	v4     string
	v5     string
	v6     string
	v7     string
	v8     []string
	v9     string
	v10    error
	v11    error
	v12    context.Context
	v13    trace.Span
	v14    string
	v15    string
	v16    error
	v17    [][]byte
	v18    map[string]any
	v19    string
	v20    string
	v21    bool
	v22    string
	v23    string
	v24    int64
	v25    int64
	v26    string
	v27    string
	v28    string
	v29    string
	v30    []any
	v31    bool
	v32    map[string]any
	v33    string
	v34    error
	defers []func()
	t36    []string
}

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep2() {
	__ractx.v2, __ractx.v3 = Open(__ractx.v1)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep6() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v3)
}
