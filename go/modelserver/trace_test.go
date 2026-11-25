package modelserver_test

import (
	"bufio"
	"os"
	"path/filepath"
	"testing"
)

type modelTraceSpan struct {
	TraceID      string            `json:"traceId"`
	SpanID       string            `json:"spanId"`
	ParentSpanID string            `json:"parentSpanId"`
	Name         string            `json:"name"`
	Kind         string            `json:"kind"`
	Attributes   map[string]string `json:"attributes"`
}

func modelTraceSpans(t *testing.T, root string) (result1 []modelTraceSpan) {
	__ractx := &_ra4dbc6bfcCtx{v0: t, v1: root}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra4dbc6bfcRecoverReturn(value)
	}()
	defer func() {
		_ra4dbc6bfcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4dbc6bfcCtx struct {
	v0     *testing.T
	v1     string
	t2     []modelTraceSpan
	v3     []string
	v4     error
	v5     []modelTraceSpan
	v6     string
	v7     *os.File
	v8     error
	v9     *bufio.Scanner
	v10    modelTraceSpan
	v11    error
	v12    error
	defers []func()
	t14    []string
}

func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep1() {
	__ractx.v0.Helper()
	__ractx.v3, __ractx.v4 = filepath.Glob(filepath.Join(__ractx.v1, "traces", "*.jsonl"))
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep5() {
	__ractx.v0.Fatalf("find trace file: %v", __ractx.v4)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcThen4() {
	__ractx._ra4dbc6bfcStep5()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIf2() {
	if __ractx._ra4dbc6bfcCond3() {
		__ractx._ra4dbc6bfcThen4()
	}
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep6() {
	__ractx.v5 = make([]modelTraceSpan, 0, 8)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcRangeValue8() {
	__ractx.t14 = __ractx.v3
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep10() {
	__ractx.v7, __ractx.v8 = os.Open(__ractx.v6)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcCond12() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep14() {
	__ractx.v0.Fatalf("open trace file: %v", __ractx.v8)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcThen13() {
	__ractx._ra4dbc6bfcStep14()
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcIf11() {
	if __ractx._ra4dbc6bfcCond12() {
		__ractx._ra4dbc6bfcThen13()
	}
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcStep15() {
	__ractx.v9 = bufio.NewScanner(__ractx.v7)
}
func (__ractx *_ra4dbc6bfcCtx) _ra4dbc6bfcCond17() bool {
	return __ractx.v9.Scan()
}
