package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func newRemoteExporter(recorder *Recorder, cfg otlpConfig) *remoteExporter {
	headers := make(http.Header)
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}
	return &remoteExporter{recorder: recorder, endpoint: cfg.endpoint,
		headers: headers, client: &http.Client{Timeout: remoteTimeout}}
}
func (e *remoteExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) (result1 error) {
	__ractx := &_ra26d63d2aCtx{v0: e, v1: spans}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra26d63d2aRecoverReturn(value)
	}()
	defer func() {
		_ra26d63d2aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra26d63d2aCtx struct {
	v0     *remoteExporter
	v1     []sdktrace.ReadOnlySpan
	t2     error
	v3     []byte
	v4     error
	v5     context.Context
	v6     context.CancelFunc
	v7     *http.Request
	v8     string
	v9     []string
	v10    string
	v11    *http.Response
	v12    []byte
	v13    error
	defers []func()
	t15    http.Header
	t16    []string
}

func (__ractx *_ra26d63d2aCtx) _ra26d63d2aCond2() bool {
	return __ractx.v0 == nil || len(__ractx.v1) == 0
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aThen3() {
	{
		__ractx.t2 = nil
		panic(_ra26d63d2aReturn)
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aIf1() {
	if __ractx._ra26d63d2aCond2() {
		__ractx._ra26d63d2aThen3()
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep4() {
	__ractx.v3, __ractx.v4 = json.Marshal(buildOTLPPayload(__ractx.v1))
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep8() {
	__ractx.v0.fail(fmt.Errorf("telemetry: encode OTLP payload: %w", __ractx.v4))
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aThen7() {
	__ractx._ra26d63d2aStep8()
	{
		__ractx.t2 = __ractx.v4
		panic(_ra26d63d2aReturn)
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aIf5() {
	if __ractx._ra26d63d2aCond6() {
		__ractx._ra26d63d2aThen7()
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep9() {
	__ractx.v5, __ractx.v6 = context.WithTimeout(context.Background(), remoteTimeout)
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep10() {
	__ractx.v7, __ractx.v4 = http.NewRequestWithContext(__ractx.v5,
		http.MethodPost, __ractx.v0.endpoint, bytes.NewReader(__ractx.v3))
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aCond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep14() {
	__ractx.v0.fail(fmt.Errorf("telemetry: build OTLP request: %w", __ractx.v4))
}
