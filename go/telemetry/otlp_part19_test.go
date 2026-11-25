package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func _radf0df408RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radf0df408Loop)
	if !_radf0df408LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radf0df408LoopMatches(signal _radf0df408Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radf0df408All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radf0df408Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRemoteFailureKeepsLocalTrace(t *testing.T) {
	__ractx := &_raafa9f227Ctx{v0: t}
	defer func() {
		value := recover()
		_raafa9f227RecoverReturn(value)
	}()
	defer func() {
		_raafa9f227RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raafa9f227Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     <-chan capturedOTLPRequest
	v3     *Recorder
	v4     error
	v5     trace.Span
	v6     error
	v7     map[string]map[string]any
	v8     bool
	defers []func()
}

func (__ractx *_raafa9f227Ctx) _raafa9f227Step1() {
	clearOTLPEnv(__ractx.v0)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step2() {
	__ractx.v1, __ractx.v2 = newOTLPCapture(__ractx.v0, http.StatusServiceUnavailable)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step3() {
	__ractx.v0.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", __ractx.v1.URL)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step4() {
	__ractx.v3, __ractx.v4 = Open(__ractx.v0.TempDir())
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step8() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v4)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Then7() {
	__ractx._raafa9f227Step8()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227If5() {
	if __ractx._raafa9f227Cond6() {
		__ractx._raafa9f227Then7()
	}
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step9() {
	_, __ractx.v5 = __ractx.v3.Start(context.Background(), "model.chat", trace.SpanKindServer)
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Step10() {
	__ractx.v5.End()
}
func (__ractx *_raafa9f227Ctx) _raafa9f227Cond12() bool {
	return __ractx.v6 != nil
}
