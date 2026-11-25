package modelserver_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func getJSON(t *testing.T, front *httptest.Server, token, path string) (result1 *http.Response, result2 []byte) {
	__ractx := &_ra9b1e1206Ctx{v0: t, v1: front, v2: token, v3: path}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra9b1e1206RecoverReturn(value)
	}()
	defer func() {
		_ra9b1e1206RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9b1e1206Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     string
	v3     string
	t4     *http.Response
	t5     []byte
	v6     *http.Request
	v7     error
	v8     *http.Response
	v9     []byte
	defers []func()
}

func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step1() {
	__ractx.v0.Helper()
	__ractx.v6, __ractx.v7 = http.NewRequest(http.MethodGet, __ractx.v1.URL+__ractx.v3, nil)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step5() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Then4() {
	__ractx._ra9b1e1206Step5()
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206If2() {
	if __ractx._ra9b1e1206Cond3() {
		__ractx._ra9b1e1206Then4()
	}
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Cond7() bool {
	return __ractx.v2 != ""
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step9() {
	__ractx.v6.Header.Set("Authorization", "Bearer "+__ractx.v2)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Then8() {
	__ractx._ra9b1e1206Step9()
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206If6() {
	if __ractx._ra9b1e1206Cond7() {
		__ractx._ra9b1e1206Then8()
	}
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step10() {
	__ractx.v8, __ractx.v7 = __ractx.v1.Client().Do(__ractx.v6)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Cond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step14() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Then13() {
	__ractx._ra9b1e1206Step14()
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206If11() {
	if __ractx._ra9b1e1206Cond12() {
		__ractx._ra9b1e1206Then13()
	}
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step15() {
	__ractx.v9, __ractx.v7 = io.ReadAll(__ractx.v8.Body)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Cond17() bool {
	return __ractx.v7 != nil
}
