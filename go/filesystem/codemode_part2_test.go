package filesystem

func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen20() {
	__ractx._raa4e7c84cStep21()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf18() {
	if __ractx._raa4e7c84cCond19() {
		__ractx._raa4e7c84cThen20()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cLoop17() {
	__ractx._raa4e7c84cIf18()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cRange15() {
	__ractx._raa4e7c84cRangeValue16()
	for _, __ractx.v6 = range __ractx.t11 {
		if _raa4e7c84cRunLoop(1, func() {
			__ractx._raa4e7c84cLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond23() bool {
	return __ractx.v5.Provenance[0].Seq == 0 || len(__ractx.v5.Provenance[0].Effects) != 1
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep25() {
	__ractx.v0.Fatalf("write proof = %+v", __ractx.v5.Provenance[0])
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen24() {
	__ractx._raa4e7c84cStep25()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf22() {
	if __ractx._raa4e7c84cCond23() {
		__ractx._raa4e7c84cThen24()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond27() bool {
	return __ractx.v5.Provenance[1].Seq != 0
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep29() {
	__ractx.v0.Fatalf("read proof has chain seq: %+v", __ractx.v5.Provenance[1])
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen28() {
	__ractx._raa4e7c84cStep29()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf26() {
	if __ractx._raa4e7c84cCond27() {
		__ractx._raa4e7c84cThen28()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep30() {
	__ractx.v7, __ractx.v8, __ractx.v4 = __ractx.v2.Tail()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond32() bool {
	return __ractx.v4 != nil || !__ractx.v8
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep34() {
	__ractx.v0.Fatalf("tail: ok=%v err=%v", __ractx.v8, __ractx.v4)
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen33() {
	__ractx._raa4e7c84cStep34()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf31() {
	if __ractx._raa4e7c84cCond32() {
		__ractx._raa4e7c84cThen33()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond36() bool {
	return __ractx.v7.Owner != "alice" || __ractx.v7.Call != "call-1"
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep38() {
	__ractx.v0.Fatalf("tail identity = owner %q call %q", __ractx.v7.Owner, __ractx.v7.Call)
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen37() {
	__ractx._raa4e7c84cStep38()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf35() {
	if __ractx._raa4e7c84cCond36() {
		__ractx._raa4e7c84cThen37()
	}
}
