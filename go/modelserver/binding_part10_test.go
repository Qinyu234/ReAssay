package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/configuration"
	"reassay/modelserver"
	"testing"
)

type _ra8cb6fde9Ctx struct {
	v0  *testing.T
	v1  *fakeVendor
	v2  string
	v3  *configuration.Store
	v4  string
	v5  configuration.Revision
	v6  string
	v7  *modelserver.Server
	v8  *httptest.Server
	v9  map[string]any
	v10 *http.Response
	v11 []byte
	v12 struct {
		Configuration *modelserver.ConfigurationBinding "json:\"configuration\""
		Tools         []modelserver.Tool                "json:\"tools\""
		Unavailable   []string                          "json:\"unavailable\""
	}
	v13    error
	v14    []string
	v15    modelserver.Tool
	v16    []string
	defers []func()
	t18    []modelserver.Tool
}

func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step2() {
	__ractx.v2, __ractx.v3 = openConfigurations(__ractx.v0)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step3() {
	__ractx.v4, __ractx.v5, __ractx.v6 = createConfiguration(__ractx.v0,
		__ractx.v3, configuration.Revision{Provider: __ractx.v1.URL(),
			Model: "config-model", Components: []configuration.Component{{Kind: "tool",
				ID: "write"}, {Kind: "tool", ID: "bash"}, {Kind: "mcp",
				ID: "webfetch"}, {Kind: "tool", ID: "read"}, {Kind: "tool",
				ID: "grep"}, {Kind: "tool", ID: "zeta"}, {Kind: "tool", ID: "alpha"}}})
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step4() {
	__ractx.v7, __ractx.v8 = newBindingServer(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step5() {
	__ractx.v9 = map[string]any{"configuration": map[string]any{"id": __ractx.v4,
		"revision": __ractx.v5.Revision, "digest": __ractx.v6},
		"tools": []any{toolPayload("bash"), toolPayload("webfetch"),
			toolPayload("write"), toolPayload("other"), toolPayload("read")}}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step6() {
	__ractx.v10, __ractx.v11 = postJSON(__ractx.v0, __ractx.v8, __ractx.v7.Token(), "/v1/catalog", __ractx.v9)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Cond8() bool {
	return __ractx.v10.StatusCode != http.StatusOK
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step10() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v10.StatusCode, __ractx.v11)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Then9() {
	__ractx._ra8cb6fde9Step10()
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9If7() {
	if __ractx._ra8cb6fde9Cond8() {
		__ractx._ra8cb6fde9Then9()
	}
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Cond12() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9IfInit13() {
	__ractx.v13 = json.Unmarshal(__ractx.v11, &__ractx.v12)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Step15() {
	__ractx.v0.Fatalf("cannot decode the catalog response: %v (%s)", __ractx.v13, __ractx.v11)
}
func (__ractx *_ra8cb6fde9Ctx) _ra8cb6fde9Then14() {
	__ractx._ra8cb6fde9Step15()
}
