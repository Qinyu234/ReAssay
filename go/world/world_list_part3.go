package world

func (__ractx *_raf64cd877Ctx) _raf64cd877Range5() {
	__ractx._raf64cd877RangeValue6()
	for _, __ractx.v6 = range __ractx.t13 {
		if _raf64cd877RunLoop(1, func() {
			__ractx._raf64cd877Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_raf64cd877Ctx) execute() {
	__ractx._raf64cd877Step1()
	__ractx._raf64cd877If2()
	__ractx._raf64cd877Range5()
	{
		__ractx.t3 = nil
		panic(_raf64cd877Return)
	}
}

var _raf64cd877Return = &struct{}{}

type _raf64cd877Loop struct {
	id        int
	breakLoop bool
}

func _raf64cd877RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf64cd877RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf64cd877Return {
		panic(value)
	}
}
func _raf64cd877RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf64cd877RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf64cd877RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf64cd877Loop)
	if !_raf64cd877LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf64cd877LoopMatches(signal _raf64cd877Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf64cd877All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf64cd877Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
