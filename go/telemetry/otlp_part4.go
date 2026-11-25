package telemetry

import (
	"encoding/base64"
	"strings"
)

func (__ractx *_rab410ba5eCtx) _rab410ba5eCond8() bool {
	return __ractx.v5 == ""
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep10() {
	__ractx.v5 = defaultLangfuseHost
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eThen9() {
	__ractx._rab410ba5eStep10()
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eIf7() {
	if __ractx._rab410ba5eCond8() {
		__ractx._rab410ba5eThen9()
	}
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep11() {
	__ractx.v6 = base64.StdEncoding.EncodeToString([]byte(__ractx.v3 + ":" + __ractx.v4))
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep12() {
	__ractx.v1.Set("Authorization", "Basic "+__ractx.v6)
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep13() {
	__ractx.v1.Set("x-langfuse-ingestion-version", langfuseVersion)
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eThen5() {
	__ractx._rab410ba5eStep6()
	__ractx._rab410ba5eIf7()
	__ractx._rab410ba5eStep11()
	__ractx._rab410ba5eStep12()
	__ractx._rab410ba5eStep13()
	{
		__ractx.t2 = langfuseEndpoint(__ractx.v5)
		panic(_rab410ba5eReturn)
	}
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eIf3() {
	if __ractx._rab410ba5eCond4() {
		__ractx._rab410ba5eThen5()
	}
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep14() {
	__ractx.v7 = strings.TrimSpace(__ractx.v0("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"))
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eCond16() bool {
	return __ractx.v7 == ""
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep18() {
	__ractx.v7 = strings.TrimSpace(__ractx.v0("OTEL_EXPORTER_OTLP_ENDPOINT"))
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eThen17() {
	__ractx._rab410ba5eStep18()
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eIf15() {
	if __ractx._rab410ba5eCond16() {
		__ractx._rab410ba5eThen17()
	}
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eCond20() bool {
	return __ractx.v7 != ""
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep22() {
	__ractx.v7 = otlpEndpoint(__ractx.v7)
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eThen21() {
	__ractx._rab410ba5eStep22()
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eIf19() {
	if __ractx._rab410ba5eCond20() {
		__ractx._rab410ba5eThen21()
	}
}
func (__ractx *_rab410ba5eCtx) execute() {
	__ractx._rab410ba5eStep1()
	__ractx._rab410ba5eStep2()
	__ractx._rab410ba5eIf3()
	__ractx._rab410ba5eStep14()
	__ractx._rab410ba5eIf15()
	__ractx._rab410ba5eIf19()
	{
		__ractx.t2 = __ractx.v7
		panic(_rab410ba5eReturn)
	}
}

var _rab410ba5eReturn = &struct{}{}
