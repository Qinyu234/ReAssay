package modelserver_test

import (
	"encoding/json"
	"net/http"
)

func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen36() {
	__ractx._rac5b2cbfdStep37()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf34() {
	if __ractx._rac5b2cbfdCond35() {
		__ractx._rac5b2cbfdThen36()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep38() {
	__ractx.v6, __ractx.v7 = getJSON(__ractx.v0, __ractx.v3, __ractx.v4, "/v1/sessions/"+__ractx.v5.ID)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond40() bool {
	return __ractx.v6.StatusCode != http.StatusOK
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep42() {
	__ractx.v0.Fatalf("read status %d: %s", __ractx.v6.StatusCode, __ractx.v7)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen41() {
	__ractx._rac5b2cbfdStep42()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf39() {
	if __ractx._rac5b2cbfdCond40() {
		__ractx._rac5b2cbfdThen41()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond44() bool {
	return __ractx.v13 != nil
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIfInit45() {
	__ractx.v13 = json.Unmarshal(__ractx.v7, &__ractx.v12)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep47() {
	__ractx.v0.Fatal(__ractx.v13)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen46() {
	__ractx._rac5b2cbfdStep47()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf43() {
	__ractx._rac5b2cbfdIfInit45()
	if __ractx._rac5b2cbfdCond44() {
		__ractx._rac5b2cbfdThen46()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond49() bool {
	return len(__ractx.v12.Records) != 4
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep51() {
	__ractx.v0.Fatalf("records = %d: %+v", len(__ractx.v12.Records), __ractx.v12.Records)
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen50() {
	__ractx._rac5b2cbfdStep51()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf48() {
	if __ractx._rac5b2cbfdCond49() {
		__ractx._rac5b2cbfdThen50()
	}
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep52() {
	__ractx.v14 = 0
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep53() {
	__ractx.v15 = 0
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdRangeValue55() {
	__ractx.t18 = __ractx.v12.Records
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdCond58() bool {
	return __ractx.v16.Role == "assistant"
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdStep60() {
	__ractx.v14++
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdThen59() {
	__ractx._rac5b2cbfdStep60()
}
func (__ractx *_rac5b2cbfdCtx) _rac5b2cbfdIf57() {
	if __ractx._rac5b2cbfdCond58() {
		__ractx._rac5b2cbfdThen59()
	}
}
