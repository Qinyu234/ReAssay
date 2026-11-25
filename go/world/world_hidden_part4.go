package world

import "os"

func (__ractx *_raa92879a5Ctx) _raa92879a5IfInit31() {
	__ractx.v11 = copyFile(__ractx.v3, __ractx.v5)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then32() {
	{
		__ractx.t2 = __ractx.v11
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If29() {
	__ractx._raa92879a5IfInit31()
	if __ractx._raa92879a5Cond30() {
		__ractx._raa92879a5Then32()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then28() {
	__ractx._raa92879a5If29()
	{
		__ractx.t2 = os.Remove(__ractx.v3)
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If25() {
	__ractx._raa92879a5IfInit27()
	if __ractx._raa92879a5Cond26() {
		__ractx._raa92879a5Then28()
	}
}
func (__ractx *_raa92879a5Ctx) execute() {
	{
		deferFn := __ractx.v0.invalidateNames
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raa92879a5Step1()
	__ractx._raa92879a5If2()
	__ractx._raa92879a5Step5()
	__ractx._raa92879a5If6()
	__ractx._raa92879a5Step13()
	__ractx._raa92879a5If14()
	__ractx._raa92879a5If17()
	__ractx._raa92879a5If21()
	__ractx._raa92879a5If25()
	{
		__ractx.t2 = nil
		panic(_raa92879a5Return)
	}
}

var _raa92879a5Return = &struct{}{}

type _raa92879a5Loop struct {
	id        int
	breakLoop bool
}

func _raa92879a5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa92879a5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa92879a5Return {
		panic(value)
	}
}
func _raa92879a5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa92879a5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa92879a5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa92879a5Loop)
	if !_raa92879a5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa92879a5LoopMatches(signal _raa92879a5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa92879a5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
