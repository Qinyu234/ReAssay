package bash

func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Cond2() bool {
	return len(__ractx.v0) < len(__ractx.v1)
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Then3() {
	{
		__ractx.t2 = false
		panic(_rab9ee6c54Return)
	}
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54If1() {
	if __ractx._rab9ee6c54Cond2() {
		__ractx._rab9ee6c54Then3()
	}
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Init5() {
	__ractx.v3 = 0
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Cond6() bool {
	return __ractx.v3 < len(__ractx.v1)
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Cond9() bool {
	return lowerASCII(__ractx.v0[__ractx.v3]) != lowerASCII(__ractx.v1[__ractx.v3])
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Then10() {
	{
		__ractx.t2 = false
		panic(_rab9ee6c54Return)
	}
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54If8() {
	if __ractx._rab9ee6c54Cond9() {
		__ractx._rab9ee6c54Then10()
	}
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Loop7() {
	__ractx._rab9ee6c54If8()
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54Post11() {
	__ractx.v3++
}
func (__ractx *_rab9ee6c54Ctx) _rab9ee6c54For4() {
	__ractx._rab9ee6c54Init5()
	for __ractx._rab9ee6c54Cond6() {
		if _rab9ee6c54RunLoop(1, func() {
			__ractx._rab9ee6c54Loop7()
		}) {
			return
		}
		__ractx._rab9ee6c54Post11()
	}
}
func (__ractx *_rab9ee6c54Ctx) execute() {
	__ractx._rab9ee6c54If1()
	__ractx._rab9ee6c54For4()
	{
		__ractx.t2 = true
		panic(_rab9ee6c54Return)
	}
}

var _rab9ee6c54Return = &struct{}{}

type _rab9ee6c54Loop struct {
	id        int
	breakLoop bool
}

func _rab9ee6c54RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab9ee6c54RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab9ee6c54Return {
		panic(value)
	}
}
func _rab9ee6c54RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab9ee6c54RecoverLoop(id, recover())
	}()
	fn()
	return
}
