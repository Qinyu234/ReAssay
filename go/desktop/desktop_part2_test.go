package desktop

import (
	"net/http/httptest"
	"testing"
)

func (__ractx *_rad9d14ff6Ctx) _rad9d14ff6Range2() {
	__ractx._rad9d14ff6RangeValue3()
	for _, __ractx.v2 = range __ractx.t6 {
		if _rad9d14ff6RunLoop(1, func() {
			__ractx._rad9d14ff6Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rad9d14ff6Ctx) execute() {
	__ractx._rad9d14ff6Step1()
	__ractx._rad9d14ff6Range2()
}

var _rad9d14ff6Return = &struct{}{}

type _rad9d14ff6Loop struct {
	id        int
	breakLoop bool
}

func _rad9d14ff6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad9d14ff6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad9d14ff6Return {
		panic(value)
	}
}
func _rad9d14ff6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad9d14ff6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad9d14ff6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad9d14ff6Loop)
	if !_rad9d14ff6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad9d14ff6LoopMatches(signal _rad9d14ff6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad9d14ff6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad9d14ff6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBrowserArgs(t *testing.T) {
	got := BrowserArgs("http://127.0.0.1:8791/")
	if len(got) != 1 || got[0] != "--app=http://127.0.0.1:8791/" {
		t.Fatalf("BrowserArgs() = %q", got)
	}
}
func TestHandlerServesModules(t *testing.T) {
	__ractx := &_rad1cdafdcCtx{v0: t}
	defer func() {
		value := recover()
		_rad1cdafdcRecoverReturn(value)
	}()
	defer func() {
		_rad1cdafdcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad1cdafdcCtx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     *httptest.ResponseRecorder
	defers []func()
}

func (__ractx *_rad1cdafdcCtx) _rad1cdafdcStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
