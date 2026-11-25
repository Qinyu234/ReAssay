package bash

func (__ractx *_raf17cbb9cCtx) _raf17cbb9cCond6() bool {
	return !__ractx.v3
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cStep8() {
	__ractx.v0.Errorf("verb %s has no sample script", __ractx.v1)
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cThen7() {
	__ractx._raf17cbb9cStep8()
	panic(_raf17cbb9cLoop{id: 1, breakLoop: false})
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cIf5() {
	if __ractx._raf17cbb9cCond6() {
		__ractx._raf17cbb9cThen7()
	}
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cCond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cIfInit11() {
	_, __ractx.v4 = ParseScript(__ractx.v2)
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cStep13() {
	__ractx.v0.Errorf("sample %q for verb %s failed to parse: %v", __ractx.v1, __ractx.v2, __ractx.v4)
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cThen12() {
	__ractx._raf17cbb9cStep13()
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cIf9() {
	__ractx._raf17cbb9cIfInit11()
	if __ractx._raf17cbb9cCond10() {
		__ractx._raf17cbb9cThen12()
	}
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cLoop3() {
	__ractx._raf17cbb9cStep4()
	__ractx._raf17cbb9cIf5()
	__ractx._raf17cbb9cIf9()
}
func (__ractx *_raf17cbb9cCtx) _raf17cbb9cRange1() {
	__ractx._raf17cbb9cRangeValue2()
	for _, __ractx.v1 = range __ractx.t6 {
		if _raf17cbb9cRunLoop(1, func() {
			__ractx._raf17cbb9cLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_raf17cbb9cCtx) execute() {
	__ractx._raf17cbb9cRange1()
}

var _raf17cbb9cReturn = &struct{}{}

type _raf17cbb9cLoop struct {
	id        int
	breakLoop bool
}

func _raf17cbb9cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf17cbb9cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf17cbb9cReturn {
		panic(value)
	}
}
func _raf17cbb9cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf17cbb9cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf17cbb9cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf17cbb9cLoop)
	if !_raf17cbb9cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
