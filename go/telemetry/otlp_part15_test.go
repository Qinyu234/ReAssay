package telemetry

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func _ra500ab9bdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra500ab9bdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestGenericOTLPExport(t *testing.T) {
	__ractx := &_radf0df408Ctx{v0: t}
	defer func() {
		value := recover()
		_radf0df408RecoverReturn(value)
	}()
	defer func() {
		_radf0df408RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _radf0df408Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     <-chan capturedOTLPRequest
	v3     *Recorder
	v4     error
	v5     string
	v6     string
	v7     trace.Span
	v8     error
	v9     capturedOTLPRequest
	v10    string
	v11    string
	v12    map[string]otlpTestSpan
	v13    otlpTestSpan
	v14    bool
	v15    string
	v16    string
	v17    string
	v18    string
	v19    map[string]map[string]any
	defers []func()
}

func (__ractx *_radf0df408Ctx) _radf0df408Step1() {
	clearOTLPEnv(__ractx.v0)
}
func (__ractx *_radf0df408Ctx) _radf0df408Step2() {
	__ractx.v1, __ractx.v2 = newOTLPCapture(__ractx.v0, http.StatusOK)
}
func (__ractx *_radf0df408Ctx) _radf0df408Step3() {
	__ractx.v0.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", __ractx.v1.URL+"/collector")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step4() {
	__ractx.v3, __ractx.v4 = Open(__ractx.v0.TempDir())
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_radf0df408Ctx) _radf0df408Step8() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v4)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then7() {
	__ractx._radf0df408Step8()
}
func (__ractx *_radf0df408Ctx) _radf0df408If5() {
	if __ractx._radf0df408Cond6() {
		__ractx._radf0df408Then7()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond10() bool {
	return __ractx.v5 != __ractx.v6
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit11() {
	__ractx.v5, __ractx.v6 = __ractx.v3.RemoteEndpoint(), __ractx.v1.URL+"/collector/v1/traces"
}
func (__ractx *_radf0df408Ctx) _radf0df408Step13() {
	__ractx.v0.Fatalf("RemoteEndpoint = %q, want %q", __ractx.v5, __ractx.v6)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then12() {
	__ractx._radf0df408Step13()
}
