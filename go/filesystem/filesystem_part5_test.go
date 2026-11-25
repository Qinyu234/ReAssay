package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_rae09be054Ctx) _rae09be054Range12() {
	__ractx._rae09be054RangeValue13()
	for _, __ractx.v5 = range __ractx.t10 {
		if _rae09be054RunLoop(1, func() {
			__ractx._rae09be054Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_rae09be054Ctx) execute() {
	__ractx._rae09be054Step1()
	__ractx._rae09be054If2()
	__ractx._rae09be054Step6()
	__ractx._rae09be054If7()
	__ractx._rae09be054Step11()
	__ractx._rae09be054Range12()
}

var _rae09be054Return = &struct{}{}

type _rae09be054Loop struct {
	id        int
	breakLoop bool
}

func _rae09be054RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae09be054RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae09be054Return {
		panic(value)
	}
}
func _rae09be054RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae09be054RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae09be054RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae09be054Loop)
	if !_rae09be054LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae09be054LoopMatches(signal _rae09be054Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae09be054All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae09be054Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPwdIsVirtualAndDoesNotLeakHostRoot(t *testing.T) {
	__ractx := &_rab4056c77Ctx{v0: t}
	defer func() {
		value := recover()
		_rab4056c77RecoverReturn(value)
	}()
	defer func() {
		_rab4056c77RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab4056c77Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     Reply
	defers []func()
}

func (__ractx *_rab4056c77Ctx) _rab4056c77Step1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
