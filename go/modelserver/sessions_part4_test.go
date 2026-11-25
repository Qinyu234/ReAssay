package modelserver_test

import (
	"encoding/json"
	"net/http"
)

func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf11() {
	if __ractx._rac5b2cbfdCond12() {
		__ractx._rac5b2cbfdThen13()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond16() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIfInit17() {
	__ractx.v10 = json.Unmarshal(__ractx.v7, &__ractx.v9)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep19() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen18() {
	__ractx._rac5b2cbfdStep19()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf15() {
	__ractx._rac5b2cbfdIfInit17()
	if __ractx._rac5b2cbfdCond16() {
		__ractx._rac5b2cbfdThen18()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond21() bool {
	return __ractx.v9.Text != "done for this round." || __ractx.v2.Hits() != 1
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep23() {
	__ractx.v0.Fatalf("reply = %+v hits = %d", __ractx.v9, __ractx.v2.Hits())
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen22() {
	__ractx._rac5b2cbfdStep23()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf20() {
	if __ractx._rac5b2cbfdCond21() {
		__ractx._rac5b2cbfdThen22()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep24() {
	__ractx.v6, __ractx.v7 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/send", __ractx.v8)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond26() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep28() {
	__ractx.v0.Fatalf("replay status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen27() {
	__ractx._rac5b2cbfdStep28()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf25() {
	if __ractx._rac5b2cbfdCond26() {
		__ractx._rac5b2cbfdThen27()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond30() bool {
	return __ractx.v11 != nil
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIfInit31() {
	__ractx.v11 = json.Unmarshal(__ractx.v7, &__ractx.v9)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep33() {
	__ractx.v0.Fatal(__ractx.v11)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen32() {
	__ractx._rac5b2cbfdStep33()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf29() {
	__ractx._rac5b2cbfdIfInit31()
	if __ractx._rac5b2cbfdCond30() {
		__ractx._rac5b2cbfdThen32()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond35() bool {
	return !__ractx.v9.Replayed || __ractx.v2.Hits() != 1
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep37() {
	__ractx.v0.Fatalf("replay = %+v hits = %d", __ractx.v9, __ractx.v2.Hits())
}
