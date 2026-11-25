package llm

func (__ractx *_rae6c4c984Ctx) _rae6c4c984Step12() {
	__ractx.v0.CacheRead = *__ractx.v1.CacheReadInputTokens
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Then11() {
	__ractx._rae6c4c984Step12()
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984If9() {
	if __ractx._rae6c4c984Cond10() {
		__ractx._rae6c4c984Then11()
	}
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Cond14() bool {
	return __ractx.v1.CacheCreationInputTokens != nil
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Step16() {
	__ractx.v0.CacheWrite = *__ractx.v1.CacheCreationInputTokens
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Then15() {
	__ractx._rae6c4c984Step16()
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984If13() {
	if __ractx._rae6c4c984Cond14() {
		__ractx._rae6c4c984Then15()
	}
}
func (__ractx *_rae6c4c984Ctx) execute() {
	__ractx._rae6c4c984If1()
	__ractx._rae6c4c984If5()
	__ractx._rae6c4c984If9()
	__ractx._rae6c4c984If13()
	{
		__ractx.t2 = __ractx.v0
		panic(_rae6c4c984Return)
	}
}

var _rae6c4c984Return = &struct{}{}

type _rae6c4c984Loop struct {
	id        int
	breakLoop bool
}

func _rae6c4c984RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae6c4c984RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae6c4c984Return {
		panic(value)
	}
}
func _rae6c4c984RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae6c4c984RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae6c4c984RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae6c4c984Loop)
	if !_rae6c4c984LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae6c4c984LoopMatches(signal _rae6c4c984Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae6c4c984All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae6c4c984Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
