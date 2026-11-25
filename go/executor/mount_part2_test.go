package executor

import "testing"

func (__ractx *_ra529a0586Ctx) _ra529a0586Cond20() bool {
	return !__ractx.v2.Valid()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Step22() {
	__ractx.v0.Fatalf("default mount is invalid: %+v", __ractx.v2)
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Then21() {
	__ractx._ra529a0586Step22()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586If19() {
	if __ractx._ra529a0586Cond20() {
		__ractx._ra529a0586Then21()
	}
}
func (__ractx *_ra529a0586Ctx) execute() {
	__ractx._ra529a0586Step1()
	__ractx._ra529a0586If2()
	__ractx._ra529a0586Step6()
	__ractx._ra529a0586If7()
	__ractx._ra529a0586If11()
	__ractx._ra529a0586If15()
	__ractx._ra529a0586If19()
}

var _ra529a0586Return = &struct{}{}

type _ra529a0586Loop struct {
	id        int
	breakLoop bool
}

func _ra529a0586RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra529a0586RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra529a0586Return {
		panic(value)
	}
}
func _ra529a0586RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra529a0586RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra529a0586RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra529a0586Loop)
	if !_ra529a0586LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra529a0586LoopMatches(signal _ra529a0586Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra529a0586All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra529a0586Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestResolveMountKeepsExplicitNames(t *testing.T) {
	__ractx := &_rad2f00a33Ctx{v0: t}
	defer func() {
		value := recover()
		_rad2f00a33RecoverReturn(value)
	}()
	defer func() {
		_rad2f00a33RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
