package modelserver_test

import (
	"io"
	"net/http"
)

func (__ractx *_raafe7ace6Ctx) _raafe7ace6If13() {
	if __ractx._raafe7ace6Cond14() {
		__ractx._raafe7ace6Then15()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step17() {
	__ractx.v7.Header.Set("Content-Type", "application/json")
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step18() {
	__ractx.v7.Header.Set("Authorization", "Bearer "+__ractx.v3.Token())
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step19() {
	__ractx.v7.Header.Set("X-ReAssay-Session", "sess-trace")
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step20() {
	__ractx.v8, __ractx.v4 = __ractx.v5.Client().Do(__ractx.v7)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond22() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step24() {
	__ractx.v0.Fatalf("send request: %v", __ractx.v4)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then23() {
	__ractx._raafe7ace6Step24()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If21() {
	if __ractx._raafe7ace6Cond22() {
		__ractx._raafe7ace6Then23()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step25() {
	__ractx.v9, __ractx.v4 = io.ReadAll(__ractx.v8.Body)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond27() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step29() {
	__ractx.v8.Body.Close()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step30() {
	__ractx.v0.Fatalf("read response: %v", __ractx.v4)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then28() {
	__ractx._raafe7ace6Step29()
	__ractx._raafe7ace6Step30()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If26() {
	if __ractx._raafe7ace6Cond27() {
		__ractx._raafe7ace6Then28()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step31() {
	__ractx.v8.Body.Close()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond33() bool {
	return __ractx.v8.StatusCode != http.StatusOK
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step35() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v8.StatusCode, __ractx.v9)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then34() {
	__ractx._raafe7ace6Step35()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If32() {
	if __ractx._raafe7ace6Cond33() {
		__ractx._raafe7ace6Then34()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step36() {
	__ractx.v10 = modelTraceSpans(__ractx.v0, __ractx.v2)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6RangeValue38() {
	__ractx.t28 = __ractx.v10
}
