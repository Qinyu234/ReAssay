package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

type _ra5ec2e9ebCtx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     *http.Response
	v5     []byte
	v6     modelserver.ChatResponse
	v7     error
	v8     error
	v9     []string
	v10    modelserver.UsageLine
	v11    error
	defers []func()
}

func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep2() {
	__ractx.v4, __ractx.v5 = post(__ractx.v0, __ractx.v3,
		__ractx.v1.Token(), chatBody("req-1", __ractx.v2.URL(), "hello", false))
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond4() bool {
	return __ractx.v4.StatusCode != http.StatusOK
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep6() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v4.StatusCode, __ractx.v5)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen5() {
	__ractx._ra5ec2e9ebStep6()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf3() {
	if __ractx._ra5ec2e9ebCond4() {
		__ractx._ra5ec2e9ebThen5()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond8() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIfInit9() {
	__ractx.v7 = json.Unmarshal(__ractx.v5, &__ractx.v6)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep11() {
	__ractx.v0.Fatalf("cannot decode the response: %v (%s)", __ractx.v7, __ractx.v5)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen10() {
	__ractx._ra5ec2e9ebStep11()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf7() {
	__ractx._ra5ec2e9ebIfInit9()
	if __ractx._ra5ec2e9ebCond8() {
		__ractx._ra5ec2e9ebThen10()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond13() bool {
	return __ractx.v6.Text != "done for this round."
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep15() {
	__ractx.v0.Fatalf("text = %q", __ractx.v6.Text)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen14() {
	__ractx._ra5ec2e9ebStep15()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf12() {
	if __ractx._ra5ec2e9ebCond13() {
		__ractx._ra5ec2e9ebThen14()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond17() bool {
	return __ractx.v6.Usage.Input != 10 || __ractx.v6.Usage.Output != 5
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep19() {
	__ractx.v0.Fatalf("usage = %+v, want input=10 output=5", __ractx.v6.Usage)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen18() {
	__ractx._ra5ec2e9ebStep19()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf16() {
	if __ractx._ra5ec2e9ebCond17() {
		__ractx._ra5ec2e9ebThen18()
	}
}
