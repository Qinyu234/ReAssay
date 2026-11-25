package auth

import "testing"

func (__ractx *_ra19bd1c99Ctx) execute() {
	__ractx._ra19bd1c99Step1()
	__ractx._ra19bd1c99Step2()
	__ractx._ra19bd1c99Step3()
	__ractx._ra19bd1c99If4()
	__ractx._ra19bd1c99If9()
	__ractx._ra19bd1c99If14()
	__ractx._ra19bd1c99Step19()
	__ractx._ra19bd1c99Step20()
	__ractx._ra19bd1c99Step21()
	__ractx._ra19bd1c99If22()
	__ractx._ra19bd1c99If27()
	__ractx._ra19bd1c99If32()
	__ractx._ra19bd1c99Step37()
	__ractx._ra19bd1c99Step38()
	__ractx._ra19bd1c99Step39()
	__ractx._ra19bd1c99If40()
	__ractx._ra19bd1c99Step45()
	__ractx._ra19bd1c99Step46()
	__ractx._ra19bd1c99If47()
	__ractx._ra19bd1c99If52()
}

var _ra19bd1c99Return = &struct{}{}

type _ra19bd1c99Loop struct {
	id        int
	breakLoop bool
}

func _ra19bd1c99RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra19bd1c99RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra19bd1c99Return {
		panic(value)
	}
}
func _ra19bd1c99RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra19bd1c99RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra19bd1c99RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra19bd1c99Loop)
	if !_ra19bd1c99LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra19bd1c99LoopMatches(signal _ra19bd1c99Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra19bd1c99All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra19bd1c99Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestA3EmptySet(t *testing.T) {
	__ractx := &_ra60897dcbCtx{v0: t}
	defer func() {
		value := recover()
		_ra60897dcbRecoverReturn(value)
	}()
	defer func() {
		_ra60897dcbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
