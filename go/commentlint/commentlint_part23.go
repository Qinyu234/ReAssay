package commentlint

func (__ractx *_raf455fa3bCtx) _raf455fa3bCond7() bool {
	return __ractx.v4+4 <= len(__ractx.v1) && string(__ractx.v1[__ractx.v4:__ractx.v4+4]) == "<!--"
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep9() {
	__ractx.v5 = __ractx.v4
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep10() {
	__ractx.v6 = -1
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bInit12() {
	__ractx.v7 = __ractx.v4 + 4
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bCond13() bool {
	return __ractx.v7+3 <= len(__ractx.v1)
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bCond16() bool {
	return string(__ractx.v1[__ractx.v7:__ractx.v7+3]) == "-->"
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep18() {
	__ractx.v6 = __ractx.v7 + 3
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bThen17() {
	__ractx._raf455fa3bStep18()
	panic(_raf455fa3bLoop{id: 2, breakLoop: true})
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bIf15() {
	if __ractx._raf455fa3bCond16() {
		__ractx._raf455fa3bThen17()
	}
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bLoop14() {
	__ractx._raf455fa3bIf15()
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bPost19() {
	__ractx.v7++
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bFor11() {
	__ractx._raf455fa3bInit12()
	for __ractx._raf455fa3bCond13() {
		if _raf455fa3bRunLoop(2, func() {
			__ractx._raf455fa3bLoop14()
		}) {
			return
		}
		__ractx._raf455fa3bPost19()
	}
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bCond21() bool {
	return __ractx.v6 < 0
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep23() {
	__ractx.v6 = len(__ractx.v1)
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bThen22() {
	__ractx._raf455fa3bStep23()
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bIf20() {
	if __ractx._raf455fa3bCond21() {
		__ractx._raf455fa3bThen22()
	}
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep24() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v5, __ractx.v6))
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep25() {
	__ractx.v4 = __ractx.v6
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bThen8() {
	__ractx._raf455fa3bStep9()
	__ractx._raf455fa3bStep10()
	__ractx._raf455fa3bFor11()
	__ractx._raf455fa3bIf20()
	__ractx._raf455fa3bStep24()
	__ractx._raf455fa3bStep25()
	panic(_raf455fa3bLoop{id: 1, breakLoop: false})
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bIf6() {
	if __ractx._raf455fa3bCond7() {
		__ractx._raf455fa3bThen8()
	}
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bStep26() {
	__ractx.v4++
}
