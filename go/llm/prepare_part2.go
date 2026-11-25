package llm

import (
	"bytes"
	"net/http"
	"strings"
)

func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step15() {
	__ractx.v9, __ractx.v10, __ractx.v8 = encode(__ractx.v7.Wire, __ractx.v2, __ractx.v3)
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then18() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, __ractx.v8
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If16() {
	if __ractx._raa38b95f2Cond17() {
		__ractx._raa38b95f2Then18()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step19() {
	__ractx.v11 = strings.TrimRight(__ractx.v7.BaseURL, "/") + __ractx.v10
	__ractx.v12, __ractx.v8 = http.NewRequestWithContext(__ractx.v0,
		http.MethodPost, __ractx.v11, bytes.NewReader(__ractx.v9))
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond21() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then22() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, __ractx.v8
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If20() {
	if __ractx._raa38b95f2Cond21() {
		__ractx._raa38b95f2Then22()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step23() {
	__ractx.v12.Header.Set("Content-Type", "application/json")
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond25() bool {
	return __ractx.v3
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step27() {
	__ractx.v12.Header.Set("Accept", "text/event-stream")
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then26() {
	__ractx._raa38b95f2Step27()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If24() {
	if __ractx._raa38b95f2Cond25() {
		__ractx._raa38b95f2Then26()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step28() {
	__ractx.v13, __ractx.v8 = __ractx.v1.key(__ractx.v2.Provider, __ractx.v7)
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Cond30() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Then31() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = Vendor{}, nil, __ractx.v8
		panic(_raa38b95f2Return)
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2If29() {
	if __ractx._raa38b95f2Cond30() {
		__ractx._raa38b95f2Then31()
	}
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Case33() bool {
	return __ractx.t15 == authBearer
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Step35() {
	__ractx.v12.Header.Set("Authorization", "Bearer "+__ractx.v13)
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2CaseBody34() {
	__ractx._raa38b95f2Step35()
}
func (__ractx *_raa38b95f2Ctx) _raa38b95f2Case36() bool {
	return __ractx.t15 == authAnthropic
}
