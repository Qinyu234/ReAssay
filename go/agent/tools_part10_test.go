package agent

func (__ractx *_raf1247a64Ctx) _raf1247a64Step11() {
	__ractx.v0.Errorf("malformed arguments for %s were not returned to the model: %q", __ractx.v4, __ractx.v5.Output)
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Then10() {
	__ractx._raf1247a64Step11()
}
func (__ractx *_raf1247a64Ctx) _raf1247a64If8() {
	if __ractx._raf1247a64Cond9() {
		__ractx._raf1247a64Then10()
	}
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Loop6() {
	__ractx._raf1247a64Step7()
	__ractx._raf1247a64If8()
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Range4() {
	__ractx._raf1247a64RangeValue5()
	for _, __ractx.v4 = range __ractx.t7 {
		if _raf1247a64RunLoop(1, func() {
			__ractx._raf1247a64Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Cond13() bool {
	return len(__ractx.v1.commands) != 0 || len(__ractx.v2.calls) != 0
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Step15() {
	__ractx.v0.Fatalf("malformed arguments were still executed: %v %v", __ractx.v1.commands, __ractx.v2.calls)
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Then14() {
	__ractx._raf1247a64Step15()
}
func (__ractx *_raf1247a64Ctx) _raf1247a64If12() {
	if __ractx._raf1247a64Cond13() {
		__ractx._raf1247a64Then14()
	}
}
func (__ractx *_raf1247a64Ctx) execute() {
	__ractx._raf1247a64Step1()
	__ractx._raf1247a64Step2()
	__ractx._raf1247a64Step3()
	__ractx._raf1247a64Range4()
	__ractx._raf1247a64If12()
}

var _raf1247a64Return = &struct{}{}

type _raf1247a64Loop struct {
	id        int
	breakLoop bool
}

func _raf1247a64RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf1247a64RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf1247a64Return {
		panic(value)
	}
}
func _raf1247a64RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf1247a64RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf1247a64RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf1247a64Loop)
	if !_raf1247a64LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf1247a64LoopMatches(signal _raf1247a64Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
