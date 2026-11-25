package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

type _rafd8982bfCtx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     string
	v5     *http.Response
	v6     *http.Response
	v7     string
	v8     *http.Response
	v9     []byte
	v10    string
	v11    *http.Response
	v12    []byte
	defers []func()
}

func (__ractx *_rafd8982bfCtx) _rafd8982bfStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep2() {
	__ractx.v4 = chatBody("req-5", __ractx.v2.URL(), "hello", false)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfCond4() bool {
	return __ractx.v5.StatusCode != http.StatusUnauthorized
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIfInit5() {
	__ractx.v5, _ = post(__ractx.v0, __ractx.v3, "", __ractx.v4)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep7() {
	__ractx.v0.Fatalf("without a token: status code %d, want 401", __ractx.v5.StatusCode)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfThen6() {
	__ractx._rafd8982bfStep7()
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIf3() {
	__ractx._rafd8982bfIfInit5()
	if __ractx._rafd8982bfCond4() {
		__ractx._rafd8982bfThen6()
	}
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfCond9() bool {
	return __ractx.v6.StatusCode != http.StatusUnauthorized
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIfInit10() {
	__ractx.v6, _ = post(__ractx.v0, __ractx.v3, "wrong", __ractx.v4)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep12() {
	__ractx.v0.Fatalf("wrong token: status code %d, want 401", __ractx.v6.StatusCode)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfThen11() {
	__ractx._rafd8982bfStep12()
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIf8() {
	__ractx._rafd8982bfIfInit10()
	if __ractx._rafd8982bfCond9() {
		__ractx._rafd8982bfThen11()
	}
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep13() {
	__ractx.v7 = chatBody("", __ractx.v2.URL(), "hello", false)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfCond15() bool {
	return __ractx.v8.StatusCode != http.StatusBadRequest
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIfInit16() {
	__ractx.v8, __ractx.v9 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v7)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep18() {
	__ractx.v0.Fatalf("missing id: status code %d, want 400: %s", __ractx.v8.StatusCode, __ractx.v9)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfThen17() {
	__ractx._rafd8982bfStep18()
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIf14() {
	__ractx._rafd8982bfIfInit16()
	if __ractx._rafd8982bfCond15() {
		__ractx._rafd8982bfThen17()
	}
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep19() {
	__ractx.v10 = chatBody("req-6", "ftp://nothing", "hello", false)
}
