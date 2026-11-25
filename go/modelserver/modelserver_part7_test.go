package modelserver_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func send(front *httptest.Server, token, body string) (result1 *http.Response, result2 []byte, result3 error) {
	__ractx := &_ra4da2650bCtx{v0: front, v1: token, v2: body}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_ra4da2650bRecoverReturn(value)
	}()
	defer func() {
		_ra4da2650bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4da2650bCtx struct {
	v0     *httptest.Server
	v1     string
	v2     string
	t3     *http.Response
	t4     []byte
	t5     error
	v6     *http.Request
	v7     error
	v8     *http.Response
	v9     []byte
	defers []func()
}

func (__ractx *_ra4da2650bCtx) _ra4da2650bStep1() {
	__ractx.v6, __ractx.v7 = http.NewRequest(http.MethodPost, __ractx.v0.URL+"/v1/chat", strings.NewReader(__ractx.v2))
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bCond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bThen4() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = nil, nil, __ractx.v7
		panic(_ra4da2650bReturn)
	}
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bIf2() {
	if __ractx._ra4da2650bCond3() {
		__ractx._ra4da2650bThen4()
	}
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bStep5() {
	__ractx.v6.Header.Set("Content-Type", "application/json")
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bCond7() bool {
	return __ractx.v1 != ""
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bStep9() {
	__ractx.v6.Header.Set("Authorization", "Bearer "+__ractx.v1)
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bThen8() {
	__ractx._ra4da2650bStep9()
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bIf6() {
	if __ractx._ra4da2650bCond7() {
		__ractx._ra4da2650bThen8()
	}
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bStep10() {
	__ractx.v8, __ractx.v7 = __ractx.v0.Client().Do(__ractx.v6)
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bCond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bThen13() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = nil, nil, __ractx.v7
		panic(_ra4da2650bReturn)
	}
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bIf11() {
	if __ractx._ra4da2650bCond12() {
		__ractx._ra4da2650bThen13()
	}
}
func (__ractx *_ra4da2650bCtx) _ra4da2650bStep14() {
	__ractx.v9, __ractx.v7 = io.ReadAll(__ractx.v8.Body)
}
