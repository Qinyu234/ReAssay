package codemode

import "testing"

func (__ractx *_ra8459ef59Ctx) _ra8459ef59IfInit13() {
	_, __ractx.v3 = Compile("user-1", "# empty")
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Step15() {
	__ractx.v0.Fatal("empty source compiled successfully")
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Then14() {
	__ractx._ra8459ef59Step15()
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59If11() {
	__ractx._ra8459ef59IfInit13()
	if __ractx._ra8459ef59Cond12() {
		__ractx._ra8459ef59Then14()
	}
}
func (__ractx *_ra8459ef59Ctx) execute() {
	__ractx._ra8459ef59If1()
	__ractx._ra8459ef59If6()
	__ractx._ra8459ef59If11()
}

var _ra8459ef59Return = &struct{}{}

type _ra8459ef59Loop struct {
	id        int
	breakLoop bool
}

func _ra8459ef59RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8459ef59RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8459ef59Return {
		panic(value)
	}
}
func _ra8459ef59RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8459ef59RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8459ef59RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8459ef59Loop)
	if !_ra8459ef59LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8459ef59LoopMatches(signal _ra8459ef59Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8459ef59All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8459ef59Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestStagesReturnsDefensiveCopy(t *testing.T) {
	__ractx := &_ra7630a84aCtx{v0: t}
	defer func() {
		value := recover()
		_ra7630a84aRecoverReturn(value)
	}()
	defer func() {
		_ra7630a84aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7630a84aCtx struct {
	v0     *testing.T
	v1     *Program
	v2     error
	v3     []Stage
	v4     Stage
	defers []func()
}
