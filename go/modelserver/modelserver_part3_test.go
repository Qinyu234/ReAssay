package modelserver_test

import (
	"encoding/json"
	"io"
	"net/http"
)

func _ra998c7fffRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra998c7fffReturn {
		panic(value)
	}
}
func _ra998c7fffRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra998c7fffRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra998c7fffRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra998c7fffLoop)
	if !_ra998c7fffLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra998c7fffLoopMatches(signal _ra998c7fffLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra998c7fffAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra998c7fffAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func readFakeVendorRequest(r *http.Request) fakeVendorRequest {
	raw, _ := io.ReadAll(r.Body)
	var req fakeVendorRequest
	_ = json.Unmarshal(raw, &req)
	return req
}
func (v *fakeVendor) recordHit(req fakeVendorRequest,
	r *http.Request) (result1 int, result2 <-chan struct{}, result3 bool) {
	__ractx := &_radc1cb55aCtx{v0: v, v1: req, v2: r}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_radc1cb55aRecoverReturn(value)
	}()
	defer func() {
		_radc1cb55aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _radc1cb55aCtx struct {
	v0 *fakeVendor
	v1 fakeVendorRequest
	v2 *http.Request
	t3 int
	t4 <-chan struct{}
	t5 bool
	v6 int
	v7 float64
	v8 struct {
		Function struct {
			Name string "json:\"name\""
		} "json:\"function\""
	}
	defers []func()
	t10    []struct {
		Function struct {
			Name string "json:\"name\""
		} "json:\"function\""
	}
}

func (__ractx *_radc1cb55aCtx) _radc1cb55aStep1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep2() {
	__ractx.v0.hits++
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep3() {
	__ractx.v6 = __ractx.v0.hits
}
