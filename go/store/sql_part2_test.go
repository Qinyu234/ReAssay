package store

import "testing"

type _rafd99d5a2Loop struct {
	id        int
	breakLoop bool
}

func _rafd99d5a2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafd99d5a2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafd99d5a2Return {
		panic(value)
	}
}
func _rafd99d5a2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafd99d5a2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafd99d5a2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafd99d5a2Loop)
	if !_rafd99d5a2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafd99d5a2LoopMatches(signal _rafd99d5a2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafd99d5a2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafd99d5a2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestResumeModelSwitch(t *testing.T) {
	__ractx := &_rac03fe994Ctx{v0: t}
	defer func() {
		value := recover()
		_rac03fe994RecoverReturn(value)
	}()
	defer func() {
		_rac03fe994RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac03fe994Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     error
	v5     *Session
	v6     *Session
	defers []func()
}

func (__ractx *_rac03fe994Ctx) _rac03fe994Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Then5() {
	__ractx._rac03fe994Step6()
}
