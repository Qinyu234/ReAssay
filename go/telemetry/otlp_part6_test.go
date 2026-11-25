package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

type _ra500ab9bdCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     <-chan capturedOTLPRequest
	v3     *Recorder
	v4     error
	v5     string
	v6     string
	v7     string
	v8     context.Context
	v9     trace.Span
	v10    trace.Span
	v11    error
	v12    map[string]map[string]any
	v13    string
	v14    capturedOTLPRequest
	v15    string
	v16    string
	v17    string
	v18    string
	v19    otlpTestPayload
	v20    string
	v21    map[string]otlpTestSpan
	v22    otlpTestSpan
	v23    bool
	v24    otlpTestSpan
	v25    string
	v26    string
	v27    string
	v28    string
	v29    string
	v30    string
	v31    otlpTestAttribute
	v32    map[string]int
	v33    error
	v34    map[string]int
	v35    string
	v36    int
	v37    bool
	defers []func()
	t39    map[string]int
}

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep1() {
	clearOTLPEnv(__ractx.v0)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep2() {
	__ractx.v1, __ractx.v2 = newOTLPCapture(__ractx.v0, http.StatusOK)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep3() {
	__ractx.v0.Setenv("LANGFUSE_PUBLIC_KEY", "pk-lf-test")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep4() {
	__ractx.v0.Setenv("LANGFUSE_SECRET_KEY", "sk-lf-test")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep5() {
	__ractx.v0.Setenv("LANGFUSE_HOST", __ractx.v1.URL)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep6() {
	__ractx.v0.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "https://ignored.example/v1/traces")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep7() {
	__ractx.v3, __ractx.v4 = Open(__ractx.v0.TempDir())
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep11() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v4)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen10() {
	__ractx._ra500ab9bdStep11()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf8() {
	if __ractx._ra500ab9bdCond9() {
		__ractx._ra500ab9bdThen10()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond13() bool {
	return __ractx.v5 != __ractx.v6
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit14() {
	__ractx.v5, __ractx.v6 = __ractx.v3.RemoteEndpoint(), __ractx.v1.URL+langfuseTracesPath
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep16() {
	__ractx.v0.Fatalf("RemoteEndpoint = %q, want %q", __ractx.v5, __ractx.v6)
}
