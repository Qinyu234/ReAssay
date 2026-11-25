package telemetry

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func _raeccf1c57RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raeccf1c57Return {
		panic(value)
	}
}
func _raeccf1c57RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raeccf1c57RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raeccf1c57RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raeccf1c57Loop)
	if !_raeccf1c57LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raeccf1c57LoopMatches(signal _raeccf1c57Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raeccf1c57All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raeccf1c57Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestW3CRoundTrip(t *testing.T) {
	__ractx := &_ra4cba08beCtx{v0: t}
	defer func() {
		value := recover()
		_ra4cba08beRecoverReturn(value)
	}()
	defer func() {
		_ra4cba08beRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4cba08beCtx struct {
	v0     *testing.T
	v1     *Recorder
	v2     error
	v3     *Recorder
	v4     *httptest.Server
	v5     chan struct{}
	v6     *httptest.Server
	v7     *http.Response
	v8     error
	v9     error
	v10    error
	v11    map[string]map[string]any
	v12    map[string]map[string]any
	v13    map[string]any
	v14    bool
	v15    map[string]any
	v16    string
	v17    string
	v18    string
	v19    string
	v20    map[string]any
	v21    string
	defers []func()
	t23    map[string]map[string]any
}

func (__ractx *_ra4cba08beCtx) _ra4cba08beStep1() {
	__ractx.v1, __ractx.v2 = Open(__ractx.v0.TempDir())
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep5() {
	__ractx.v0.Fatalf("Open A: %v", __ractx.v2)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen4() {
	__ractx._ra4cba08beStep5()
}
