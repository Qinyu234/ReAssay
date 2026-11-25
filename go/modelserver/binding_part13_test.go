package modelserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reassay/configuration"
	"reassay/modelserver"
	"testing"
)

type _ra98128027Ctx struct {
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
		Tools       []modelserver.Tool "json:\"tools\""
		Unavailable []string           "json:\"unavailable\""
	}
	v13    error
	v14    []string
	defers []func()
}

func (__ractx *_ra98128027Ctx) _ra98128027Step1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_ra98128027Ctx) _ra98128027Step2() {
	__ractx.v2, __ractx.v3 = openConfigurations(__ractx.v0)
}
func (__ractx *_ra98128027Ctx) _ra98128027Step3() {
	__ractx.v4, __ractx.v5, __ractx.v6 = createConfiguration(__ractx.v0,
		__ractx.v3, configuration.Revision{Provider: __ractx.v1.URL(), Model: "config-model"})
}
func (__ractx *_ra98128027Ctx) _ra98128027Step4() {
	__ractx.v7, __ractx.v8 = newBindingServer(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_ra98128027Ctx) _ra98128027Step5() {
	__ractx.v9 = map[string]any{"configuration": map[string]any{"id": __ractx.v4,
		"revision": __ractx.v5.Revision, "digest": __ractx.v6}, "tools": []any{toolPayload("bash")}}
}
func (__ractx *_ra98128027Ctx) _ra98128027Step6() {
	__ractx.v10, __ractx.v11 = postJSON(__ractx.v0, __ractx.v8, __ractx.v7.Token(), "/v1/catalog", __ractx.v9)
}
func (__ractx *_ra98128027Ctx) _ra98128027Cond8() bool {
	return __ractx.v10.StatusCode != http.StatusOK
}
func (__ractx *_ra98128027Ctx) _ra98128027Step10() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v10.StatusCode, __ractx.v11)
}
func (__ractx *_ra98128027Ctx) _ra98128027Then9() {
	__ractx._ra98128027Step10()
}
func (__ractx *_ra98128027Ctx) _ra98128027If7() {
	if __ractx._ra98128027Cond8() {
		__ractx._ra98128027Then9()
	}
}
func (__ractx *_ra98128027Ctx) _ra98128027Cond12() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra98128027Ctx) _ra98128027IfInit13() {
	__ractx.v13 = json.Unmarshal(__ractx.v11, &__ractx.v12)
}
func (__ractx *_ra98128027Ctx) _ra98128027Step15() {
	__ractx.v0.Fatalf("cannot decode the catalog response: %v", __ractx.v13)
}
func (__ractx *_ra98128027Ctx) _ra98128027Then14() {
	__ractx._ra98128027Step15()
}
func (__ractx *_ra98128027Ctx) _ra98128027If11() {
	__ractx._ra98128027IfInit13()
	if __ractx._ra98128027Cond12() {
		__ractx._ra98128027Then14()
	}
}
func (__ractx *_ra98128027Ctx) _ra98128027Cond17() bool {
	return __ractx.v12.Tools == nil || len(__ractx.v12.Tools) != 0
}
func (__ractx *_ra98128027Ctx) _ra98128027Step19() {
	__ractx.v0.Fatalf("the catalog should be an empty array when there are no tool components, got %v", __ractx.v12.Tools)
}
func (__ractx *_ra98128027Ctx) _ra98128027Then18() {
	__ractx._ra98128027Step19()
}
