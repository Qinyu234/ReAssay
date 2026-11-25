package store

import "testing"

func (__ractx *_raa2f3e417Ctx) _raa2f3e417Range33() {
	__ractx._raa2f3e417RangeValue34()
	for __ractx.v10 = range __ractx.t12 {
		if _raa2f3e417RunLoop(1, func() {
			__ractx._raa2f3e417Loop35()
		}) {
			return
		}
	}
}
func (__ractx *_raa2f3e417Ctx) execute() {
	__ractx._raa2f3e417Step1()
	__ractx._raa2f3e417Step2()
	__ractx._raa2f3e417Step3()
	__ractx._raa2f3e417If4()
	__ractx._raa2f3e417Step8()
	__ractx._raa2f3e417If9()
	__ractx._raa2f3e417If14()
	__ractx._raa2f3e417Step19()
	{
		deferFn := __ractx.v8.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raa2f3e417Step20()
	__ractx._raa2f3e417If21()
	__ractx._raa2f3e417If25()
	__ractx._raa2f3e417If29()
	__ractx._raa2f3e417Range33()
}

var _raa2f3e417Return = &struct{}{}

type _raa2f3e417Loop struct {
	id        int
	breakLoop bool
}

func _raa2f3e417RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa2f3e417RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa2f3e417Return {
		panic(value)
	}
}
func _raa2f3e417RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa2f3e417RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa2f3e417RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa2f3e417Loop)
	if !_raa2f3e417LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa2f3e417LoopMatches(signal _raa2f3e417Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa2f3e417All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa2f3e417Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestIsUniqueRecognizesPrimaryKeyConflict(t *testing.T) {
	__ractx := &_ra850701ccCtx{v0: t}
	defer func() {
		value := recover()
		_ra850701ccRecoverReturn(value)
	}()
	defer func() {
		_ra850701ccRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
