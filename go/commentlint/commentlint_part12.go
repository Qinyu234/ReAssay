package commentlint

func (__ractx *_radb82c5fdCtx) _radb82c5fdCond21() bool {
	return __ractx.v4 < len(__ractx.v1) && __ractx.v1[__ractx.v4] != '\n'
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep23() {
	__ractx.v4++
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdLoop22() {
	__ractx._radb82c5fdStep23()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdFor20() {
	for __ractx._radb82c5fdCond21() {
		if _radb82c5fdRunLoop(2, func() {
			__ractx._radb82c5fdLoop22()
		}) {
			return
		}
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep24() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v5, __ractx.v4))
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCaseBody17() {
	__ractx._radb82c5fdStep18()
	__ractx._radb82c5fdStep19()
	__ractx._radb82c5fdFor20()
	__ractx._radb82c5fdStep24()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase25() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '*'
	})
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep27() {
	__ractx.v6 = __ractx.v4
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep28() {
	__ractx.v4 += 2
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCond30() bool {
	return __ractx.v4+1 < len(__ractx.v1) && !(__ractx.v1[__ractx.v4] == '*' && __ractx.v1[__ractx.v4+1] == '/')
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep32() {
	__ractx.v4++
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdLoop31() {
	__ractx._radb82c5fdStep32()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdFor29() {
	for __ractx._radb82c5fdCond30() {
		if _radb82c5fdRunLoop(3, func() {
			__ractx._radb82c5fdLoop31()
		}) {
			return
		}
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCond34() bool {
	return __ractx.v4+1 < len(__ractx.v1)
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep36() {
	__ractx.v4 += 2
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdThen35() {
	__ractx._radb82c5fdStep36()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdIf33() {
	if __ractx._radb82c5fdCond34() {
		__ractx._radb82c5fdThen35()
		return
	} else {
		__ractx._radb82c5fdElse37()
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep38() {
	__ractx.v4 = len(__ractx.v1)
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdElse37() {
	__ractx._radb82c5fdStep38()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep39() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v6, __ractx.v4))
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCaseBody26() {
	__ractx._radb82c5fdStep27()
	__ractx._radb82c5fdStep28()
	__ractx._radb82c5fdFor29()
	__ractx._radb82c5fdIf33()
	__ractx._radb82c5fdStep39()
}
