package world

import "os"

func (__ractx *_raf91109f3Ctx) _raf91109f3Then36() {
	{
		__ractx.t3 = __ractx.v13
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If33() {
	__ractx._raf91109f3IfInit35()
	if __ractx._raf91109f3Cond34() {
		__ractx._raf91109f3Then36()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then32() {
	__ractx._raf91109f3If33()
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If30() {
	if __ractx._raf91109f3Cond31() {
		__ractx._raf91109f3Then32()
	}
}
func (__ractx *_raf91109f3Ctx) execute() {
	{
		deferFn := __ractx.v0.invalidateNames
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raf91109f3Step1()
	__ractx._raf91109f3If2()
	__ractx._raf91109f3If5()
	__ractx._raf91109f3Step9()
	__ractx._raf91109f3If10()
	__ractx._raf91109f3Step13()
	__ractx._raf91109f3If14()
	__ractx._raf91109f3If30()
	{
		__ractx.t3 = os.Rename(__ractx.v4, __ractx.v7)
		panic(_raf91109f3Return)
	}
}

var _raf91109f3Return = &struct{}{}

type _raf91109f3Loop struct {
	id        int
	breakLoop bool
}

func _raf91109f3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf91109f3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf91109f3Return {
		panic(value)
	}
}
func _raf91109f3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf91109f3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf91109f3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf91109f3Loop)
	if !_raf91109f3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf91109f3LoopMatches(signal _raf91109f3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf91109f3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf91109f3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
