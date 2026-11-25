package configuration_test

import "testing"

func (__ractx *_ra951152feCtx) execute() {
	__ractx._ra951152feStep1()
	__ractx._ra951152feStep2()
	__ractx._ra951152feStep3()
	__ractx._ra951152feStep4()
	__ractx._ra951152feStep5()
	__ractx._ra951152feIf6()
	__ractx._ra951152feStep10()
	__ractx._ra951152feIf11()
	__ractx._ra951152feStep15()
	__ractx._ra951152feStep16()
	__ractx._ra951152feStep17()
	__ractx._ra951152feIf18()
	__ractx._ra951152feIf22()
	__ractx._ra951152feStep26()
	__ractx._ra951152feIf27()
	__ractx._ra951152feIf31()
	__ractx._ra951152feStep36()
	__ractx._ra951152feStep37()
	__ractx._ra951152feIf38()
	__ractx._ra951152feIf42()
	__ractx._ra951152feStep46()
	__ractx._ra951152feIf47()
	__ractx._ra951152feIf51()
}

var _ra951152feReturn = &struct{}{}

type _ra951152feLoop struct {
	id        int
	breakLoop bool
}

func _ra951152feRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra951152feRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra951152feReturn {
		panic(value)
	}
}
func _ra951152feRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra951152feRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra951152feRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra951152feLoop)
	if !_ra951152feLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra951152feLoopMatches(signal _ra951152feLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra951152feAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra951152feAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestUnknownComponentKindRejected(t *testing.T) {
	__ractx := &_ra741e9bddCtx{v0: t}
	defer func() {
		value := recover()
		_ra741e9bddRecoverReturn(value)
	}()
	defer func() {
		_ra741e9bddRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
