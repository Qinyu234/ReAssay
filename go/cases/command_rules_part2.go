package cases

func (__ractx *_rab965e78eCtx) _rab965e78eCase15() {
	if __ractx._rab965e78eCase9() {
		__ractx._rab965e78eCaseBody10()
		return
	} else {
		__ractx._rab965e78eCase14()
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase16() {
	if __ractx._rab965e78eCase7() {
		__ractx._rab965e78eCaseBody8()
		return
	} else {
		__ractx._rab965e78eCase15()
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eCase17() {
	if __ractx._rab965e78eCase5() {
		__ractx._rab965e78eCaseBody6()
		return
	} else {
		__ractx._rab965e78eCase16()
	}
}
func (__ractx *_rab965e78eCtx) _rab965e78eSwitch4() {
	__ractx.t4 = __ractx.v0
	__ractx._rab965e78eCase17()
}
func (__ractx *_rab965e78eCtx) execute() {
	__ractx._rab965e78eIf1()
	__ractx._rab965e78eSwitch4()
}

var _rab965e78eReturn = &struct{}{}

type _rab965e78eLoop struct {
	id        int
	breakLoop bool
}

func _rab965e78eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab965e78eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab965e78eReturn {
		panic(value)
	}
}
func _rab965e78eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab965e78eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab965e78eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab965e78eLoop)
	if !_rab965e78eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab965e78eLoopMatches(signal _rab965e78eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab965e78eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab965e78eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isUVPythonTest(argv []string) bool {
	if len(argv) < 2 || argv[0] != "uv" {
		return false
	}
	return allArgs(argv, []string{"run", "python", "-m", "unittest"})
}
