package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func _rac5b2cbfdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac5b2cbfdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac5b2cbfdReturn {
		panic(value)
	}
}
func _rac5b2cbfdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac5b2cbfdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac5b2cbfdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac5b2cbfdLoop)
	if !_rac5b2cbfdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac5b2cbfdLoopMatches(signal _rac5b2cbfdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac5b2cbfdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac5b2cbfdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSessionRejectsPrefixChangeAndPromptIDReuse(t *testing.T) {
	__ractx := &_rad35392d8Ctx{v0: t}
	defer func() {
		value := recover()
		_rad35392d8RecoverReturn(value)
	}()
	defer func() {
		_rad35392d8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad35392d8Ctx struct {
	v0     *testing.T
	v1     *modelserver.Server
	v2     *fakeVendor
	v3     *httptest.Server
	v4     string
	v5     modelserver.SessionSummary
	v6     map[string]any
	v7     *http.Response
	v8     []byte
	defers []func()
}

func (__ractx *_rad35392d8Ctx) _rad35392d8Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newServer(__ractx.v0, 2)
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step2() {
	__ractx.v4 = __ractx.v1.Token()
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step3() {
	__ractx.v5 = createTestSession(__ractx.v0, __ractx.v3, __ractx.v4, __ractx.v2.URL())
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step4() {
	__ractx.v6 = map[string]any{"id": "send-1", "system": "prefix one", "prompt": "first"}
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step5() {
	__ractx.v7, __ractx.v8 = postJSON(__ractx.v0, __ractx.v3,
		__ractx.v4, "/v1/sessions/"+__ractx.v5.ID+"/send", __ractx.v6)
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Cond7() bool {
	return __ractx.v7.StatusCode != http.StatusOK
}
func (__ractx *_rad35392d8Ctx) _rad35392d8Step9() {
	__ractx.v0.Fatalf("first send status %d: %s", __ractx.v7.StatusCode, __ractx.v8)
}
