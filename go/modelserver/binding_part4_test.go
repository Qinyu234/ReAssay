package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/configuration"
	"reassay/modelserver"
	"strings"
	"testing"
)

type _ra6af25edcCtx struct {
	v0     *testing.T
	v1     *fakeVendor
	v2     string
	v3     *configuration.Store
	v4     string
	v5     configuration.Revision
	v6     string
	v7     *modelserver.Server
	v8     *httptest.Server
	v9     string
	v10    map[string]any
	v11    *http.Response
	v12    []byte
	v13    modelserver.ChatResponse
	v14    error
	v15    vendorCall
	v16    modelserver.ChatResponse
	v17    error
	v18    []byte
	v19    error
	v20    modelserver.UsageLine
	v21    error
	defers []func()
}

func (__ractx *_ra6af25edcCtx) _ra6af25edcStep1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep2() {
	__ractx.v2, __ractx.v3 = openConfigurations(__ractx.v0)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep3() {
	__ractx.v4, __ractx.v5, __ractx.v6 = createConfiguration(__ractx.v0,
		__ractx.v3, configuration.Revision{Provider: __ractx.v1.URL(),
			Model: "config-model", Components: []configuration.Component{{Kind: "tool",
				ID: "bash"}}, Params: configuration.Params{Temperature: 0.7, MaxOutput: 321}})
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep4() {
	__ractx.v7, __ractx.v8 = newBindingServer(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep5() {
	__ractx.v9 = strings.Repeat("ab", 32)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep6() {
	__ractx.v10 = map[string]any{"id": "req-binding-1",
		"configuration": map[string]any{"id": __ractx.v4,
			"revision": __ractx.v5.Revision, "digest": __ractx.v6},
		"context_digest": __ractx.v9, "messages": []any{map[string]any{"role": "user",
			"text": "hello"}}, "tools": []any{toolPayload("bash")}}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep7() {
	__ractx.v11, __ractx.v12 = postJSON(__ractx.v0, __ractx.v8, __ractx.v7.Token(), "/v1/chat", __ractx.v10)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond9() bool {
	return __ractx.v11.StatusCode != http.StatusOK
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep11() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v11.StatusCode, __ractx.v12)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen10() {
	__ractx._ra6af25edcStep11()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf8() {
	if __ractx._ra6af25edcCond9() {
		__ractx._ra6af25edcThen10()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond13() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIfInit14() {
	__ractx.v14 = json.Unmarshal(__ractx.v12, &__ractx.v13)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep16() {
	__ractx.v0.Fatalf("cannot decode the response: %v (%s)", __ractx.v14, __ractx.v12)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen15() {
	__ractx._ra6af25edcStep16()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf12() {
	__ractx._ra6af25edcIfInit14()
	if __ractx._ra6af25edcCond13() {
		__ractx._ra6af25edcThen15()
	}
}
