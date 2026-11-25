package modelserver_test

import "testing"

func (__ractx *_ra2f4a51d7Ctx) _ra2f4a51d7If16() {
	if __ractx._ra2f4a51d7Cond17() {
		__ractx._ra2f4a51d7Then18()
	}
}
func (__ractx *_ra2f4a51d7Ctx) execute() {
	__ractx._ra2f4a51d7Step1()
	__ractx._ra2f4a51d7Step2()
	__ractx._ra2f4a51d7Step3()
	__ractx._ra2f4a51d7Step4()
	__ractx._ra2f4a51d7Step5()
	__ractx._ra2f4a51d7Step6()
	__ractx._ra2f4a51d7If7()
	__ractx._ra2f4a51d7Step11()
	__ractx._ra2f4a51d7If12()
	__ractx._ra2f4a51d7If16()
}

var _ra2f4a51d7Return = &struct{}{}

type _ra2f4a51d7Loop struct {
	id        int
	breakLoop bool
}

func _ra2f4a51d7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2f4a51d7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2f4a51d7Return {
		panic(value)
	}
}
func _ra2f4a51d7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2f4a51d7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2f4a51d7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2f4a51d7Loop)
	if !_ra2f4a51d7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2f4a51d7LoopMatches(signal _ra2f4a51d7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2f4a51d7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2f4a51d7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAuthAndValidation(t *testing.T) {
	__ractx := &_rafd8982bfCtx{v0: t}
	defer func() {
		value := recover()
		_rafd8982bfRecoverReturn(value)
	}()
	defer func() {
		_rafd8982bfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
