package configuration_test

import "testing"

func (__ractx *_ra7917ec1bCtx) execute() {
	__ractx._ra7917ec1bStep1()
	__ractx._ra7917ec1bStep2()
	__ractx._ra7917ec1bStep3()
	__ractx._ra7917ec1bIf4()
	__ractx._ra7917ec1bStep8()
	__ractx._ra7917ec1bIf9()
	__ractx._ra7917ec1bStep13()
	__ractx._ra7917ec1bStep14()
	__ractx._ra7917ec1bStep15()
	__ractx._ra7917ec1bStep16()
	__ractx._ra7917ec1bIf17()
	__ractx._ra7917ec1bIf22()
	__ractx._ra7917ec1bIf27()
	__ractx._ra7917ec1bStep32()
	__ractx._ra7917ec1bIf33()
	__ractx._ra7917ec1bIf37()
	__ractx._ra7917ec1bStep41()
	__ractx._ra7917ec1bIf42()
	__ractx._ra7917ec1bIf46()
}

var _ra7917ec1bReturn = &struct{}{}

type _ra7917ec1bLoop struct {
	id        int
	breakLoop bool
}

func _ra7917ec1bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7917ec1bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7917ec1bReturn {
		panic(value)
	}
}
func _ra7917ec1bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7917ec1bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7917ec1bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7917ec1bLoop)
	if !_ra7917ec1bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7917ec1bLoopMatches(signal _ra7917ec1bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7917ec1bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7917ec1bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReloadCorruptFileKeepsPreviousState(t *testing.T) {
	__ractx := &_ra890d4149Ctx{v0: t}
	defer func() {
		value := recover()
		_ra890d4149RecoverReturn(value)
	}()
	defer func() {
		_ra890d4149RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
