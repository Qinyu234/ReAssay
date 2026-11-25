package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_rab2de1e08Ctx) _rab2de1e08Then17() {
	__ractx._rab2de1e08Step18()
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08If14() {
	__ractx._rab2de1e08IfInit16()
	if __ractx._rab2de1e08Cond15() {
		__ractx._rab2de1e08Then17()
	}
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step19() {
	noInterrupt(__ractx.v0, __ractx.v2, "edit succeeded")
}
func (__ractx *_rab2de1e08Ctx) execute() {
	__ractx._rab2de1e08Step1()
	__ractx._rab2de1e08If2()
	__ractx._rab2de1e08Step7()
	__ractx._rab2de1e08If8()
	__ractx._rab2de1e08Step13()
	__ractx._rab2de1e08If14()
	__ractx._rab2de1e08Step19()
}

var _rab2de1e08Return = &struct{}{}

type _rab2de1e08Loop struct {
	id        int
	breakLoop bool
}

func _rab2de1e08RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab2de1e08RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab2de1e08Return {
		panic(value)
	}
}
func _rab2de1e08RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab2de1e08RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab2de1e08RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab2de1e08Loop)
	if !_rab2de1e08LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab2de1e08LoopMatches(signal _rab2de1e08Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab2de1e08All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab2de1e08Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBashLeavesNoMarker(t *testing.T) {
	__ractx := &_rad5541946Ctx{v0: t}
	defer func() {
		value := recover()
		_rad5541946RecoverReturn(value)
	}()
	defer func() {
		_rad5541946RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad5541946Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     error
	defers []func()
}
