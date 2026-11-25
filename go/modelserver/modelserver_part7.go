package modelserver

func (__ractx *_raf29cfd60Ctx) _raf29cfd60Loop3() {
	__ractx._raf29cfd60Step4()
	__ractx._raf29cfd60If5()
	{
		__ractx.v5 = *new(UsageLine)
	}
	__ractx._raf29cfd60If8()
	__ractx._raf29cfd60Step12()
}
func (__ractx *_raf29cfd60Ctx) _raf29cfd60Range1() {
	__ractx._raf29cfd60RangeValue2()
	for _, __ractx.v4 = range __ractx.t8 {
		if _raf29cfd60RunLoop(1, func() {
			__ractx._raf29cfd60Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raf29cfd60Ctx) execute() {
	{
		__ractx.v3 = *new([]UsageLine)
	}
	__ractx._raf29cfd60Range1()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_raf29cfd60Return)
	}
}

var _raf29cfd60Return = &struct{}{}

type _raf29cfd60Loop struct {
	id        int
	breakLoop bool
}

func _raf29cfd60RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf29cfd60RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf29cfd60Return {
		panic(value)
	}
}
func _raf29cfd60RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf29cfd60RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf29cfd60RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf29cfd60Loop)
	if !_raf29cfd60LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf29cfd60LoopMatches(signal _raf29cfd60Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf29cfd60All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf29cfd60Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
