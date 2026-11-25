package llm

import (
	"context"
	"net/http/httptest"
	"reassay/telemetry"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestCallInjectsTraceparent(t *testing.T) {
	__ractx := &_rabcfed001Ctx{v0: t}
	defer func() {
		value := recover()
		_rabcfed001RecoverReturn(value)
	}()
	defer func() {
		_rabcfed001RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabcfed001Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *telemetry.Recorder
	v4     error
	v5     context.Context
	v6     trace.Span
	v7     string
	v8     string
	v9     []string
	defers []func()
}

func (__ractx *_rabcfed001Ctx) _rabcfed001Step1() {
	__ractx.v1, __ractx.v2 = fake(__ractx.v0, `{"model":"m","choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
	__ractx.v3, __ractx.v4 = telemetry.Open(__ractx.v0.TempDir())
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step5() {
	__ractx.v0.Fatalf("open trace: %v", __ractx.v4)
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Then4() {
	__ractx._rabcfed001Step5()
}
func (__ractx *_rabcfed001Ctx) _rabcfed001If2() {
	if __ractx._rabcfed001Cond3() {
		__ractx._rabcfed001Then4()
	}
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step6() {
	__ractx.v5, __ractx.v6 = __ractx.v3.Start(context.Background(), "llm.test", trace.SpanKindClient)
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step7() {
	__ractx.v7, __ractx.v8 = telemetry.TraceIDs(__ractx.v5)
	_, __ractx.v4 = Call(__ractx.v5, &Client{HTTP: __ractx.v1.Client(), Key: func(string) (string, error) {
		return "k", nil
	}}, Request{Provider: __ractx.v1.URL, Model: "m", Messages: []Message{{Role: "user", Text: "hello"}}})
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step11() {
	__ractx.v0.Fatalf("Call: %v", __ractx.v4)
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Then10() {
	__ractx._rabcfed001Step11()
}
func (__ractx *_rabcfed001Ctx) _rabcfed001If8() {
	if __ractx._rabcfed001Cond9() {
		__ractx._rabcfed001Then10()
	}
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step12() {
	__ractx.v9 = strings.Split(__ractx.v2.header.Get("traceparent"), "-")
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Cond14() bool {
	return len(__ractx.v9) != 4
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step16() {
	__ractx.v0.Fatalf("upstream traceparent = %q", __ractx.v2.header.Get("traceparent"))
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Then15() {
	__ractx._rabcfed001Step16()
}
func (__ractx *_rabcfed001Ctx) _rabcfed001If13() {
	if __ractx._rabcfed001Cond14() {
		__ractx._rabcfed001Then15()
	}
}
