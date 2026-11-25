package world

func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep19() {
	__ractx.v5[__ractx.v7].Prev = __ractx.v6
	__ractx.v8, __ractx.v9 = __ractx.v5[__ractx.v7].digest()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dCond21() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep23() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dThen22() {
	__ractx._ra45b1a80dStep23()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dIf20() {
	if __ractx._ra45b1a80dCond21() {
		__ractx._ra45b1a80dThen22()
	}
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep24() {
	__ractx.v5[__ractx.v7].Hash = __ractx.v8
	__ractx.v6 = __ractx.v8
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dLoop18() {
	__ractx._ra45b1a80dStep19()
	__ractx._ra45b1a80dIf20()
	__ractx._ra45b1a80dStep24()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dRange16() {
	__ractx._ra45b1a80dRangeValue17()
	for __ractx.v7 = range __ractx.t13 {
		if _ra45b1a80dRunLoop(2, func() {
			__ractx._ra45b1a80dLoop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep25() {
	rewriteChain(__ractx.v0, __ractx.v2, __ractx.v5)
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dCond27() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dIfInit28() {
	__ractx.v10 = __ractx.v2.Verify()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep30() {
	__ractx.v0.Fatalf("recomputed chain should verify (this documents the boundary): %v", __ractx.v10)
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dThen29() {
	__ractx._ra45b1a80dStep30()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dIf26() {
	__ractx._ra45b1a80dIfInit28()
	if __ractx._ra45b1a80dCond27() {
		__ractx._ra45b1a80dThen29()
	}
}
func (__ractx *_ra45b1a80dCtx) execute() {
	__ractx._ra45b1a80dStep1()
	__ractx._ra45b1a80dIf2()
	__ractx._ra45b1a80dRange6()
	__ractx._ra45b1a80dStep10()
	__ractx._ra45b1a80dIf11()
	__ractx._ra45b1a80dStep15()
	__ractx._ra45b1a80dRange16()
	__ractx._ra45b1a80dStep25()
	__ractx._ra45b1a80dIf26()
}

var _ra45b1a80dReturn = &struct{}{}

type _ra45b1a80dLoop struct {
	id        int
	breakLoop bool
}

func _ra45b1a80dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
