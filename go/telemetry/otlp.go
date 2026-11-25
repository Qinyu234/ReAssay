package telemetry

import (
	"net/http"
	"net/url"
	"os"
	"strings"
)

func resolveOTLPConfig(getenv func(string) string) (result1 otlpConfig) {
	__ractx := &_ra83719a04Ctx{v0: getenv}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra83719a04RecoverReturn(value)
	}()
	defer func() {
		_ra83719a04RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra83719a04Ctx struct {
	v0     func(string) string
	t1     otlpConfig
	v2     http.Header
	v3     string
	v4     string
	v5     string
	v6     *url.URL
	v7     error
	defers []func()
	t9     string
}

func (__ractx *_ra83719a04Ctx) _ra83719a04Cond2() bool {
	return __ractx.v0 == nil
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step4() {
	__ractx.v0 = os.Getenv
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Then3() {
	__ractx._ra83719a04Step4()
}
func (__ractx *_ra83719a04Ctx) _ra83719a04If1() {
	if __ractx._ra83719a04Cond2() {
		__ractx._ra83719a04Then3()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step5() {
	__ractx.v2 = make(http.Header)
	__ractx.v3 = resolveOTLPEndpoint(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Cond7() bool {
	return __ractx.v3 == ""
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Then8() {
	{
		__ractx.t1 = otlpConfig{}
		panic(_ra83719a04Return)
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04If6() {
	if __ractx._ra83719a04Cond7() {
		__ractx._ra83719a04Then8()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step9() {
	__ractx.v4 = strings.TrimSpace(__ractx.v0("OTEL_EXPORTER_OTLP_TRACES_HEADERS"))
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Cond11() bool {
	return __ractx.v4 == ""
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step13() {
	__ractx.v4 = strings.TrimSpace(__ractx.v0("OTEL_EXPORTER_OTLP_HEADERS"))
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Then12() {
	__ractx._ra83719a04Step13()
}
func (__ractx *_ra83719a04Ctx) _ra83719a04If10() {
	if __ractx._ra83719a04Cond11() {
		__ractx._ra83719a04Then12()
	}
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step14() {
	applyHeaderSpec(__ractx.v2, __ractx.v4)
	__ractx.v5 = strings.TrimSpace(__ractx.v0("OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"))
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Cond16() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Step18() {
	__ractx.v5 = strings.TrimSpace(__ractx.v0("OTEL_EXPORTER_OTLP_PROTOCOL"))
}
func (__ractx *_ra83719a04Ctx) _ra83719a04Then17() {
	__ractx._ra83719a04Step18()
}
