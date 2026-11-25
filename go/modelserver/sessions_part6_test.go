package modelserver_test

import (
	"net/http"
	"net/url"
	"strings"
)

func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond62() bool {
	return __ractx.v16.Type == "context"
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep64() {
	__ractx.v15++
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond66() bool {
	return len(__ractx.v16.PrefixDigest) != 64
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep68() {
	__ractx.v0.Fatalf("prefix digest = %q", __ractx.v16.PrefixDigest)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen67() {
	__ractx._rac5b2cbfdStep68()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf65() {
	if __ractx._rac5b2cbfdCond66() {
		__ractx._rac5b2cbfdThen67()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen63() {
	__ractx._rac5b2cbfdStep64()
	__ractx._rac5b2cbfdIf65()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf61() {
	if __ractx._rac5b2cbfdCond62() {
		__ractx._rac5b2cbfdThen63()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdLoop56() {
	__ractx._rac5b2cbfdIf57()
	__ractx._rac5b2cbfdIf61()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdRange54() {
	__ractx._rac5b2cbfdRangeValue55()
	for _, __ractx.v16 = range __ractx.t18 {
		if _rac5b2cbfdRunLoop(1, func() {
			__ractx._rac5b2cbfdLoop56()
		}) {
			return
		}
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond70() bool {
	return __ractx.v14 != 1 || __ractx.v15 != 1
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep72() {
	__ractx.v0.Fatalf("assistants = %d contexts = %d", __ractx.v14, __ractx.v15)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen71() {
	__ractx._rac5b2cbfdStep72()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf69() {
	if __ractx._rac5b2cbfdCond70() {
		__ractx._rac5b2cbfdThen71()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep73() {
	__ractx.v6, __ractx.v7 = getJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/search?q="+url.QueryEscape("scheduler"))
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond75() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep77() {
	__ractx.v0.Fatalf("search status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen76() {
	__ractx._rac5b2cbfdStep77()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf74() {
	if __ractx._rac5b2cbfdCond75() {
		__ractx._rac5b2cbfdThen76()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond79() bool {
	return !strings.Contains(string(__ractx.v7), __ractx.v5.ID)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep81() {
	__ractx.v0.Fatalf("search missing session: %s", __ractx.v7)
}
