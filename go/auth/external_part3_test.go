package auth_test

import "testing"

func (__ractx *_ra9431a692Ctx) _ra9431a692IfInit37() {
	__ractx.v9 = __ractx.v1.Within(__ractx.v3)
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step39() {
	__ractx.v0.Fatal("user must not be contained in narrowed")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then38() {
	__ractx._ra9431a692Step39()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If35() {
	__ractx._ra9431a692IfInit37()
	if __ractx._ra9431a692Cond36() {
		__ractx._ra9431a692Then38()
	}
}
func (__ractx *_ra9431a692Ctx) execute() {
	__ractx._ra9431a692Step1()
	__ractx._ra9431a692If2()
	__ractx._ra9431a692Step6()
	__ractx._ra9431a692If7()
	__ractx._ra9431a692If11()
	__ractx._ra9431a692If15()
	__ractx._ra9431a692If20()
	__ractx._ra9431a692If25()
	__ractx._ra9431a692If30()
	__ractx._ra9431a692If35()
}

var _ra9431a692Return = &struct{}{}

type _ra9431a692Loop struct {
	id        int
	breakLoop bool
}

func _ra9431a692RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9431a692RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9431a692Return {
		panic(value)
	}
}
func _ra9431a692RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9431a692RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9431a692RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9431a692Loop)
	if !_ra9431a692LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9431a692LoopMatches(signal _ra9431a692Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9431a692All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9431a692Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExternalZeroValueAndBudgetSemantics(t *testing.T) {
	__ractx := &_ra30d03f1fCtx{v0: t}
	defer func() {
		value := recover()
		_ra30d03f1fRecoverReturn(value)
	}()
	defer func() {
		_ra30d03f1fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
