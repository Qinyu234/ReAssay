package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func TestVendorFailureIsNotCached(t *testing.T) {
	__ractx := &_ra2f4a51d7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2f4a51d7RecoverReturn(value)
	}()
	defer func() {
		_ra2f4a51d7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2f4a51d7Ctx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     string
	v5     *http.Response
	v6     []byte
	defers []func()
}

func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step2() {
	__ractx.v2.mu.Lock()
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step3() {
	__ractx.v2.failFirst = 1
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step4() {
	__ractx.v2.mu.Unlock()
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step5() {
	__ractx.v4 = chatBody("req-4", __ractx.v2.URL(), "hello", false)
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step6() {
	__ractx.v5, __ractx.v6 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v4)
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Cond8() bool {
	return __ractx.v5.StatusCode != http.StatusBadGateway
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step10() {
	__ractx.v0.Fatalf("first status code %d, want 502: %s", __ractx.v5.StatusCode, __ractx.v6)
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Then9() {
	__ractx._ra2f4a51d7Step10()
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7If7() {
	if __ractx._ra2f4a51d7Cond8() {
		__ractx._ra2f4a51d7Then9()
	}
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step11() {
	__ractx.v5, __ractx.v6 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v4)
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Cond13() bool {
	return __ractx.v5.StatusCode != http.StatusOK
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step15() {
	__ractx.v0.Fatalf("a failed call was cached: %d %s", __ractx.v5.StatusCode, __ractx.v6)
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Then14() {
	__ractx._ra2f4a51d7Step15()
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7If12() {
	if __ractx._ra2f4a51d7Cond13() {
		__ractx._ra2f4a51d7Then14()
	}
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Cond17() bool {
	return __ractx.v2.Hits() != 2
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Step19() {
	__ractx.v0.Fatalf("vendor received %d requests, want 2 (failures are not cached"+
		", so a retry must really retry)", __ractx.v2.Hits())
}
func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7Then18() {
	__ractx._ra2f4a51d7Step19()
}
