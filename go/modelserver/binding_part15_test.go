package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/configuration"
	"reassay/modelserver"
	"testing"
)

func _ra98128027RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra98128027RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra98128027Return {
		panic(value)
	}
}
func _ra98128027RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra98128027RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra98128027RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra98128027Loop)
	if !_ra98128027LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra98128027LoopMatches(signal _ra98128027Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra98128027All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra98128027Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCatalogRequiresConfiguration(t *testing.T) {
	vendor := newFakeVendor(t)
	path, _ := openConfigurations(t)
	server, front := newBindingServer(t, vendor, path)
	response, raw := postJSON(t, front, server.Token(), "/v1/catalog", map[string]any{"tools": []any{toolPayload("bash")}})
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status code %d, want 400: %s", response.StatusCode, raw)
	}
	if response, _ := postJSON(t, front, "", "/v1/catalog",
		map[string]any{}); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("without a token: status code %d, want 401", response.StatusCode)
	}
}
func TestChatDropsToolsOutsideConfiguration(t *testing.T) {
	__ractx := &_raef97b09cCtx{v0: t}
	defer func() {
		value := recover()
		_raef97b09cRecoverReturn(value)
	}()
	defer func() {
		_raef97b09cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raef97b09cCtx struct {
	v0     *testing.T
	v1     *fakeVendor
	v2     string
	v3     *configuration.Store
	v4     string
	v5     configuration.Revision
	v6     string
	v7     *modelserver.Server
	v8     *httptest.Server
	v9     map[string]any
	v10    *http.Response
	v11    []byte
	v12    []string
	defers []func()
}

func (__ractx *_raef97b09cCtx) _raef97b09cStep1() {
	__ractx.v1 = newFakeVendor(__ractx.v0)
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep2() {
	__ractx.v2, __ractx.v3 = openConfigurations(__ractx.v0)
}
