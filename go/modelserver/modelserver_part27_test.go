package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func _rafd8982bfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafd8982bfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestHealthNeedsNoToken(t *testing.T) {
	__ractx := &_ra53581c9dCtx{v0: t}
	defer func() {
		value := recover()
		_ra53581c9dRecoverReturn(value)
	}()
	defer func() {
		_ra53581c9dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra53581c9dCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *http.Response
	v3     error
	v4     map[string]any
	v5     error
	defers []func()
}

func (__ractx *_ra53581c9dCtx) _ra53581c9dStep1() {
	_, _, __ractx.v1 = newServer(__ractx.v0, 3)
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Client().Get(__ractx.v1.URL + "/v1/health")
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dStep6() {
	__ractx.v0.Fatalf("health check: %v", __ractx.v3)
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dThen5() {
	__ractx._ra53581c9dStep6()
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dIf3() {
	if __ractx._ra53581c9dCond4() {
		__ractx._ra53581c9dThen5()
	}
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dCond8() bool {
	return __ractx.v2.StatusCode != http.StatusOK
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dStep10() {
	__ractx.v0.Fatalf("status code %d", __ractx.v2.StatusCode)
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dThen9() {
	__ractx._ra53581c9dStep10()
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dIf7() {
	if __ractx._ra53581c9dCond8() {
		__ractx._ra53581c9dThen9()
	}
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dCond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dIfInit13() {
	__ractx.v5 = json.NewDecoder(__ractx.v2.Body).Decode(&__ractx.v4)
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dStep15() {
	__ractx.v0.Fatalf("cannot decode the health response: %v", __ractx.v5)
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dThen14() {
	__ractx._ra53581c9dStep15()
}
