package modelserver_test

import (
	"encoding/json"
	"net/http"
)

func (__ractx *_rab7020523Ctx) _rab7020523Step2() {
	__ractx.v4 = chatBody("req-2", __ractx.v2.URL(), "hello", false)
}
func (__ractx *_rab7020523Ctx) _rab7020523Cond4() bool {
	return __ractx.v5.StatusCode != http.StatusOK
}
func (__ractx *_rab7020523Ctx) _rab7020523IfInit5() {
	__ractx.v5, __ractx.v6 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v4)
}
func (__ractx *_rab7020523Ctx) _rab7020523Step7() {
	__ractx.v0.Fatalf("first call: %d %s", __ractx.v5.StatusCode, __ractx.v6)
}
func (__ractx *_rab7020523Ctx) _rab7020523Then6() {
	__ractx._rab7020523Step7()
}
func (__ractx *_rab7020523Ctx) _rab7020523If3() {
	__ractx._rab7020523IfInit5()
	if __ractx._rab7020523Cond4() {
		__ractx._rab7020523Then6()
	}
}
func (__ractx *_rab7020523Ctx) _rab7020523Step8() {
	__ractx.v7, __ractx.v8 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v4)
}
func (__ractx *_rab7020523Ctx) _rab7020523Cond10() bool {
	return __ractx.v7.StatusCode != http.StatusOK
}
func (__ractx *_rab7020523Ctx) _rab7020523Step12() {
	__ractx.v0.Fatalf("second call: %d %s", __ractx.v7.StatusCode, __ractx.v8)
}
func (__ractx *_rab7020523Ctx) _rab7020523Then11() {
	__ractx._rab7020523Step12()
}
func (__ractx *_rab7020523Ctx) _rab7020523If9() {
	if __ractx._rab7020523Cond10() {
		__ractx._rab7020523Then11()
	}
}
func (__ractx *_rab7020523Ctx) _rab7020523Cond14() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rab7020523Ctx) _rab7020523IfInit15() {
	__ractx.v10 = json.Unmarshal(__ractx.v8, &__ractx.v9)
}
func (__ractx *_rab7020523Ctx) _rab7020523Step17() {
	__ractx.v0.Fatalf("cannot decode the response: %v", __ractx.v10)
}
func (__ractx *_rab7020523Ctx) _rab7020523Then16() {
	__ractx._rab7020523Step17()
}
func (__ractx *_rab7020523Ctx) _rab7020523If13() {
	__ractx._rab7020523IfInit15()
	if __ractx._rab7020523Cond14() {
		__ractx._rab7020523Then16()
	}
}
func (__ractx *_rab7020523Ctx) _rab7020523Cond19() bool {
	return !__ractx.v9.Replayed
}
func (__ractx *_rab7020523Ctx) _rab7020523Step21() {
	__ractx.v0.Fatal("a second call with the same id must be marked as a replay")
}
func (__ractx *_rab7020523Ctx) _rab7020523Then20() {
	__ractx._rab7020523Step21()
}
func (__ractx *_rab7020523Ctx) _rab7020523If18() {
	if __ractx._rab7020523Cond19() {
		__ractx._rab7020523Then20()
	}
}
func (__ractx *_rab7020523Ctx) _rab7020523Cond23() bool {
	return __ractx.v2.Hits() != 1
}
func (__ractx *_rab7020523Ctx) _rab7020523Step25() {
	__ractx.v0.Fatalf("vendor received %d requests, want 1 (a resend must not be billed twice)", __ractx.v2.Hits())
}
func (__ractx *_rab7020523Ctx) _rab7020523Then24() {
	__ractx._rab7020523Step25()
}
