package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/configuration"
	"reassay/modelserver"
	"testing"
)

func _ra8b0cbafcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConfigurationBindingReloadsRevisionPublishedAfterStart(t *testing.T) {
	__ractx := &_raa9c8d32eCtx{v0: t}
	defer func() {
		value := recover()
		_raa9c8d32eRecoverReturn(value)
	}()
	defer func() {
		_raa9c8d32eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa9c8d32eCtx struct {
	v0     *testing.T
	v1     *fakeVendor
	v2     string
	v3     *configuration.Store
	v4     string
	v5     *modelserver.Server
	v6     *httptest.Server
	v7     *configuration.Store
	v8     error
	v9     configuration.Revision
	v10    string
	v11    map[string]any
	v12    *http.Response
	v13    []byte
	v14    modelserver.ChatResponse
	v15    error
	defers []func()
}

func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep2() {
	__ractx.v2, __ractx.v3 = openConfigurations(__ractx.v0)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep3() {
	__ractx.v4, _, _ = createConfiguration(__ractx.v0, __ractx.v3,
		configuration.Revision{Provider: __ractx.v1.URL(), Model: "config-model-v1"})
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep4() {
	__ractx.v5, __ractx.v6 = newBindingServer(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep5() {
	__ractx.v7, __ractx.v8 = configuration.Open(__ractx.v2)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep9() {
	__ractx.v0.Fatalf("open second config store: %v", __ractx.v8)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen8() {
	__ractx._raa9c8d32eStep9()
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf6() {
	if __ractx._raa9c8d32eCond7() {
		__ractx._raa9c8d32eThen8()
	}
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep10() {
	__ractx.v0.Cleanup(func() {
		_ = __ractx.v7.Close()
	})
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep11() {
	_, __ractx.v9, __ractx.v8 = __ractx.v7.Publish(__ractx.v4,
		1, "test configuration", configuration.Revision{Provider: __ractx.v1.URL(), Model: "config-model-v2"})
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep15() {
	__ractx.v0.Fatalf("publish revision 2: %v", __ractx.v8)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen14() {
	__ractx._raa9c8d32eStep15()
}
