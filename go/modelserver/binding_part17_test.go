package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/configuration"
	"reassay/modelserver"
	"testing"
)

func _raef97b09cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raef97b09cLoop)
	if !_raef97b09cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raef97b09cLoopMatches(signal _raef97b09cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raef97b09cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raef97b09cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConfigurationTemperatureZeroStaysUnspecified(t *testing.T) {
	vendor := newFakeVendor(t)
	path, store := openConfigurations(t)
	id, revision, digest := createConfiguration(t, store,
		configuration.Revision{Provider: vendor.URL(), Model: "config-model", Params: configuration.Params{Temperature: 0}})
	server, front := newBindingServer(t, vendor, path)
	response, raw := postJSON(t, front, server.Token(), "/v1/chat",
		map[string]any{"id": "req-zero-temperature",
			"configuration": map[string]any{"id": id, "revision": revision.Revision,
				"digest": digest}, "messages": []any{map[string]any{"role": "user", "text": "hello"}}})
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	if vendor.last().temperature != nil {
		t.Fatalf("temperature=0 in the configuration should not be passed to t"+
			"he vendor as an explicit value: %v", *vendor.last().temperature)
	}
}
func TestFailedCallRecordsBindingInUsage(t *testing.T) {
	__ractx := &_ra8b0cbafcCtx{v0: t}
	defer func() {
		value := recover()
		_ra8b0cbafcRecoverReturn(value)
	}()
	defer func() {
		_ra8b0cbafcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8b0cbafcCtx struct {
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
	v10    *http.Response
	v11    []byte
	v12    []byte
	v13    error
	v14    modelserver.UsageLine
	v15    error
	defers []func()
}

func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep2() {
	__ractx.v1.mu.Lock()
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep3() {
	__ractx.v1.failFirst = 1
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep4() {
	__ractx.v1.mu.Unlock()
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep5() {
	__ractx.v2, __ractx.v3 = openConfigurations(__ractx.v0)
}
