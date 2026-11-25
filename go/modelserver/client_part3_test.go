package modelserver_test

import (
	"net/http/httptest"
	"reassay/modelserver"
	"testing"
)

func (__ractx *_rac2a03279Ctx) execute() {
	__ractx._rac2a03279Step1()
	__ractx._rac2a03279Step2()
	__ractx._rac2a03279Step3()
	__ractx._rac2a03279If4()
	__ractx._rac2a03279If8()
	__ractx._rac2a03279If12()
	__ractx._rac2a03279If16()
	__ractx._rac2a03279Step20()
	__ractx._rac2a03279Step21()
	__ractx._rac2a03279Step22()
	__ractx._rac2a03279If23()
}

var _rac2a03279Return = &struct{}{}

type _rac2a03279Loop struct {
	id        int
	breakLoop bool
}

func _rac2a03279RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac2a03279RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac2a03279Return {
		panic(value)
	}
}
func _rac2a03279RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac2a03279RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac2a03279RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac2a03279Loop)
	if !_rac2a03279LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac2a03279LoopMatches(signal _rac2a03279Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac2a03279All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac2a03279Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestClientChatReturnsToolCalls(t *testing.T) {
	__ractx := &_ra1032227dCtx{v0: t}
	defer func() {
		value := recover()
		_ra1032227dRecoverReturn(value)
	}()
	defer func() {
		_ra1032227dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1032227dCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     string
	v3     *clientVendor
	v4     *modelserver.Client
	v5     *modelserver.ChatResponse
	v6     error
	v7     modelserver.ToolCall
	defers []func()
}

func (__ractx *_ra1032227dCtx) _ra1032227dStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newModelServer(__ractx.v0)
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep2() {
	__ractx.v3.mu.Lock()
}
