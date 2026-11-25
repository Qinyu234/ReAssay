package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func TestUsageReportsRequestsAndRecent(t *testing.T) {
	__ractx := &_ra2920185fCtx{v0: t}
	defer func() {
		value := recover()
		_ra2920185fRecoverReturn(value)
	}()
	defer func() {
		_ra2920185fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2920185fCtx struct {
	v0 *testing.T
	v1 *modelserver.Server
	v2 *fakeVendor
	v3 *httptest.Server
	v4 *http.Response
	v5 []byte
	v6 *http.Request
	v7 error
	v8 *http.Response
	v9 struct {
		Requests *int              "json:\"requests\""
		Recent   []json.RawMessage "json:\"recent\""
	}
	v10    error
	defers []func()
}

func (__ractx *_ra2920185fCtx) _ra2920185fStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond3() bool {
	return __ractx.v4.StatusCode != http.StatusOK
}
func (__ractx *_ra2920185fCtx) _ra2920185fIfInit4() {
	__ractx.v4, __ractx.v5 = post(__ractx.v0, __ractx.v3,
		__ractx.v1.Token(), chatBody("req-usage", __ractx.v2.URL(), "hello", false))
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep6() {
	__ractx.v0.Fatalf("send a chat first: status code %d: %s", __ractx.v4.StatusCode, __ractx.v5)
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen5() {
	__ractx._ra2920185fStep6()
}
func (__ractx *_ra2920185fCtx) _ra2920185fIf2() {
	__ractx._ra2920185fIfInit4()
	if __ractx._ra2920185fCond3() {
		__ractx._ra2920185fThen5()
	}
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep7() {
	__ractx.v6, __ractx.v7 = http.NewRequest(http.MethodGet, __ractx.v3.URL+"/v1/usage", nil)
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond9() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep11() {
	__ractx.v0.Fatalf("build usage request: %v", __ractx.v7)
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen10() {
	__ractx._ra2920185fStep11()
}
func (__ractx *_ra2920185fCtx) _ra2920185fIf8() {
	if __ractx._ra2920185fCond9() {
		__ractx._ra2920185fThen10()
	}
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep12() {
	__ractx.v6.Header.Set("Authorization", "Bearer "+__ractx.v1.Token())
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep13() {
	__ractx.v8, __ractx.v7 = __ractx.v3.Client().Do(__ractx.v6)
}
func (__ractx *_ra2920185fCtx) _ra2920185fCond15() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2920185fCtx) _ra2920185fStep17() {
	__ractx.v0.Fatalf("read usage: %v", __ractx.v7)
}
func (__ractx *_ra2920185fCtx) _ra2920185fThen16() {
	__ractx._ra2920185fStep17()
}
