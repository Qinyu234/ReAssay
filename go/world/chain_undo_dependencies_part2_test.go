package world

func (__ractx *_rae776401bCtx) _rae776401bThen18() {
	__ractx._rae776401bStep19()
}
func (__ractx *_rae776401bCtx) _rae776401bIf16() {
	if __ractx._rae776401bCond17() {
		__ractx._rae776401bThen18()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bCond21() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae776401bCtx) _rae776401bIfInit22() {
	_, __ractx.v6 = __ractx.v2.UndoN(__ractx.v1, 2)
}
func (__ractx *_rae776401bCtx) _rae776401bStep24() {
	__ractx.v0.Fatalf("the undo depending on the previous inverse was wrongly rejected: %v", __ractx.v6)
}
func (__ractx *_rae776401bCtx) _rae776401bThen23() {
	__ractx._rae776401bStep24()
}
func (__ractx *_rae776401bCtx) _rae776401bIf20() {
	__ractx._rae776401bIfInit22()
	if __ractx._rae776401bCond21() {
		__ractx._rae776401bThen23()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bCond26() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rae776401bCtx) _rae776401bIfInit27() {
	__ractx.v7, __ractx.v8 = __ractx.v1.ExistsFile("p")
}
func (__ractx *_rae776401bCtx) _rae776401bStep29() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rae776401bCtx) _rae776401bThen28() {
	__ractx._rae776401bStep29()
}
func (__ractx *_rae776401bCtx) _rae776401bIf25() {
	__ractx._rae776401bIfInit27()
	if __ractx._rae776401bCond26() {
		__ractx._rae776401bThen28()
		return
	} else {
		__ractx._rae776401bElse30()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bCond32() bool {
	return __ractx.v7
}
func (__ractx *_rae776401bCtx) _rae776401bStep34() {
	__ractx.v0.Fatal("p should not exist after undo")
}
func (__ractx *_rae776401bCtx) _rae776401bThen33() {
	__ractx._rae776401bStep34()
}
func (__ractx *_rae776401bCtx) _rae776401bIf31() {
	if __ractx._rae776401bCond32() {
		__ractx._rae776401bThen33()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bElse30() {
	__ractx._rae776401bIf31()
}
func (__ractx *_rae776401bCtx) _rae776401bCond36() bool {
	return __ractx.v1.IsHidden("p")
}
func (__ractx *_rae776401bCtx) _rae776401bStep38() {
	__ractx.v0.Fatal("p should not remain in the hidden set after undo")
}
func (__ractx *_rae776401bCtx) _rae776401bThen37() {
	__ractx._rae776401bStep38()
}
func (__ractx *_rae776401bCtx) _rae776401bIf35() {
	if __ractx._rae776401bCond36() {
		__ractx._rae776401bThen37()
	}
}
