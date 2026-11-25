package bash

func (__ractx *_raf18aea27Ctx) _raf18aea27Then10() {
	__ractx._raf18aea27Step11()
	__ractx._raf18aea27If12()
}
func (__ractx *_raf18aea27Ctx) _raf18aea27If8() {
	if __ractx._raf18aea27Cond9() {
		__ractx._raf18aea27Then10()
	}
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Cond19() bool {
	return __ractx.v7.subshell
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step21() {
	__ractx.v10 = __ractx.v7.base
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Then20() {
	__ractx._raf18aea27Step21()
}
func (__ractx *_raf18aea27Ctx) _raf18aea27If18() {
	if __ractx._raf18aea27Cond19() {
		__ractx._raf18aea27Then20()
	}
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Then6() {
	__ractx._raf18aea27Step7()
	__ractx._raf18aea27If8()
	__ractx._raf18aea27If18()
}
func (__ractx *_raf18aea27Ctx) _raf18aea27If4() {
	if __ractx._raf18aea27Cond5() {
		__ractx._raf18aea27Then6()
		return
	} else {
		__ractx._raf18aea27Else22()
	}
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Cond24() bool {
	return __ractx.v0.state != nil
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step26() {
	__ractx.v8, __ractx.v9 = __ractx.v0.state.lastExit, __ractx.v0.state.lastErr
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Then25() {
	__ractx._raf18aea27Step26()
}
func (__ractx *_raf18aea27Ctx) _raf18aea27If23() {
	if __ractx._raf18aea27Cond24() {
		__ractx._raf18aea27Then25()
	}
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Else22() {
	__ractx._raf18aea27If23()
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step27() {
	__ractx.v0.record(__ractx.v8, __ractx.v9)
}
func (__ractx *_raf18aea27Ctx) execute() {
	__ractx._raf18aea27Step1()
	__ractx._raf18aea27Step2()
	__ractx._raf18aea27Step3()
	__ractx._raf18aea27If4()
	__ractx._raf18aea27Step27()
	{
		__ractx.t2, __ractx.t3, __ractx.t4, __ractx.t5, __ractx.t6 = "", __ractx.v8, nil, __ractx.v10, __ractx.v9
		panic(_raf18aea27Return)
	}
}

var _raf18aea27Return = &struct{}{}

type _raf18aea27Loop struct {
	id        int
	breakLoop bool
}

func _raf18aea27RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf18aea27RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf18aea27Return {
		panic(value)
	}
}
