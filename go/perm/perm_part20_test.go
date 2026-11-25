package perm

import "testing"

func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step39() {
	__ractx.v0.Fatalf("delegation should be allowed after keeping delegate: %v", __ractx.v7)
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then38() {
	__ractx._ra488bb6d8Step39()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If35() {
	__ractx._ra488bb6d8IfInit37()
	if __ractx._ra488bb6d8Cond36() {
		__ractx._ra488bb6d8Then38()
	}
}
func (__ractx *_ra488bb6d8Ctx) execute() {
	__ractx._ra488bb6d8Step1()
	__ractx._ra488bb6d8Step2()
	__ractx._ra488bb6d8Step3()
	__ractx._ra488bb6d8Step4()
	__ractx._ra488bb6d8If5()
	__ractx._ra488bb6d8If9()
	__ractx._ra488bb6d8If13()
	__ractx._ra488bb6d8If17()
	__ractx._ra488bb6d8If22()
	__ractx._ra488bb6d8Step26()
	__ractx._ra488bb6d8If27()
	__ractx._ra488bb6d8If31()
	__ractx._ra488bb6d8If35()
}

var _ra488bb6d8Return = &struct{}{}

type _ra488bb6d8Loop struct {
	id        int
	breakLoop bool
}

func _ra488bb6d8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra488bb6d8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra488bb6d8Return {
		panic(value)
	}
}
func _ra488bb6d8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra488bb6d8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra488bb6d8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra488bb6d8Loop)
	if !_ra488bb6d8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra488bb6d8LoopMatches(signal _ra488bb6d8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra488bb6d8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra488bb6d8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNarrowRejectsWidening(t *testing.T) {
	__ractx := &_rabf50c199Ctx{v0: t}
	defer func() {
		value := recover()
		_rabf50c199RecoverReturn(value)
	}()
	defer func() {
		_rabf50c199RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
