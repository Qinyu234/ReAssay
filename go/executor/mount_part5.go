package executor

func (__ractx *_raf509ff27Ctx) _raf509ff27Switch7() {
	__ractx._raf509ff27Case11()
}
func (__ractx *_raf509ff27Ctx) _raf509ff27Loop6() {
	__ractx._raf509ff27Switch7()
}
func (__ractx *_raf509ff27Ctx) _raf509ff27Range4() {
	__ractx._raf509ff27RangeValue5()
	for _, __ractx.v2 = range __ractx.t4 {
		if _raf509ff27RunLoop(1, func() {
			__ractx._raf509ff27Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_raf509ff27Ctx) execute() {
	__ractx._raf509ff27If1()
	__ractx._raf509ff27Range4()
	{
		__ractx.t1 = true
		panic(_raf509ff27Return)
	}
}

var _raf509ff27Return = &struct{}{}

type _raf509ff27Loop struct {
	id        int
	breakLoop bool
}

func _raf509ff27RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf509ff27RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf509ff27Return {
		panic(value)
	}
}
func _raf509ff27RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf509ff27RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf509ff27RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf509ff27Loop)
	if !_raf509ff27LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf509ff27LoopMatches(signal _raf509ff27Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf509ff27All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf509ff27Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
