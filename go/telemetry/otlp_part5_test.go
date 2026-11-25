package telemetry

import "testing"

func (__ractx *_ra23afea1Ctx) _ra23afea1Case16() {
	if __ractx._ra23afea1Case6() {
		__ractx._ra23afea1CaseBody7()
		return
	} else {
		__ractx._ra23afea1Case15()
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case17() {
	if __ractx._ra23afea1Case4() {
		__ractx._ra23afea1CaseBody5()
		return
	} else {
		__ractx._ra23afea1Case16()
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Switch3() {
	__ractx._ra23afea1Case17()
}
func (__ractx *_ra23afea1Ctx) execute() {
	__ractx._ra23afea1Step1()
	__ractx._ra23afea1Step2()
	__ractx._ra23afea1Switch3()
}

var _ra23afea1Return = &struct{}{}

type _ra23afea1Loop struct {
	id        int
	breakLoop bool
}

func _ra23afea1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra23afea1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra23afea1Return {
		panic(value)
	}
}
func _ra23afea1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra23afea1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra23afea1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra23afea1Loop)
	if !_ra23afea1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra23afea1LoopMatches(signal _ra23afea1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra23afea1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra23afea1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestLangfuseOTLPExport(t *testing.T) {
	__ractx := &_ra500ab9bdCtx{v0: t}
	defer func() {
		value := recover()
		_ra500ab9bdRecoverReturn(value)
	}()
	defer func() {
		_ra500ab9bdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
