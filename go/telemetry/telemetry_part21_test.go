package telemetry

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func _raa31978eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa31978eLoop)
	if !_raa31978eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa31978eLoopMatches(signal _raa31978eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa31978eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa31978eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMiddlewareInvalidTraceparent(t *testing.T) {
	__ractx := &_raf8e3b6f6Ctx{v0: t}
	defer func() {
		value := recover()
		_raf8e3b6f6RecoverReturn(value)
	}()
	defer func() {
		_raf8e3b6f6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf8e3b6f6Ctx struct {
	v0     *testing.T
	v1     *Recorder
	v2     error
	v3     http.Handler
	v4     *http.Request
	v5     *httptest.ResponseRecorder
	v6     error
	v7     [][]byte
	v8     map[string]any
	v9     bool
	v10    string
	v11    string
	v12    string
	v13    string
	v14    string
	defers []func()
}

func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step1() {
	__ractx.v1, __ractx.v2 = Open(__ractx.v0.TempDir())
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step5() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v2)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then4() {
	__ractx._raf8e3b6f6Step5()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If2() {
	if __ractx._raf8e3b6f6Cond3() {
		__ractx._raf8e3b6f6Then4()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step6() {
	__ractx.v3 = __ractx.v1.Middleware("bad", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step7() {
	__ractx.v4 = httptest.NewRequest(http.MethodGet, "/broken", nil)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step8() {
	__ractx.v4.Header.Set("traceparent", "00-not-a-trace-id-not-a-span-id-01")
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step9() {
	__ractx.v5 = httptest.NewRecorder()
}
