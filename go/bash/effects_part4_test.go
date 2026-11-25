package bash

func (__ractx *_raf82e4b8Ctx) _raf82e4b8If54() {
	if __ractx._raf82e4b8Cond55() {
		__ractx._raf82e4b8Then56()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Loop53() {
	__ractx._raf82e4b8If54()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Range51() {
	__ractx._raf82e4b8RangeValue52()
	for _, __ractx.v10 = range __ractx.t12 {
		if _raf82e4b8RunLoop(1, func() {
			__ractx._raf82e4b8Loop53()
		}) {
			return
		}
	}
}
func (__ractx *_raf82e4b8Ctx) execute() {
	__ractx._raf82e4b8Step1()
	__ractx._raf82e4b8If2()
	__ractx._raf82e4b8Step6()
	__ractx._raf82e4b8If7()
	__ractx._raf82e4b8Step12()
	__ractx._raf82e4b8If13()
	__ractx._raf82e4b8If17()
	__ractx._raf82e4b8If21()
	__ractx._raf82e4b8Step25()
	__ractx._raf82e4b8If26()
	__ractx._raf82e4b8If30()
	__ractx._raf82e4b8Step34()
	__ractx._raf82e4b8If35()
	__ractx._raf82e4b8If39()
	__ractx._raf82e4b8If43()
	__ractx._raf82e4b8If47()
	__ractx._raf82e4b8Range51()
}

var _raf82e4b8Return = &struct{}{}

type _raf82e4b8Loop struct {
	id        int
	breakLoop bool
}

func _raf82e4b8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf82e4b8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf82e4b8Return {
		panic(value)
	}
}
func _raf82e4b8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf82e4b8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf82e4b8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf82e4b8Loop)
	if !_raf82e4b8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf82e4b8LoopMatches(signal _raf82e4b8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf82e4b8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf82e4b8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
