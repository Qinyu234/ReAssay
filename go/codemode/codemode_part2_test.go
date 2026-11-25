package codemode

import "reassay/world"

func (__ractx *_ra138900fCtx) _ra138900fCond20() bool {
	return _raAny(func() bool {
		return len(__ractx.v3[0].Effects) != 1
	}, func() bool {
		return __ractx.v3[0].Effects[0].Kind !=
			world.KindRedirect
	}, func() bool {
		return __ractx.v3[0].Effects[0].Path != "a.txt"
	})
}
func (__ractx *_ra138900fCtx) _ra138900fStep22() {
	__ractx.v0.Fatalf("first stage effects = %+v", __ractx.v3[0].Effects)
}
func (__ractx *_ra138900fCtx) _ra138900fThen21() {
	__ractx._ra138900fStep22()
}
func (__ractx *_ra138900fCtx) _ra138900fIf19() {
	if __ractx._ra138900fCond20() {
		__ractx._ra138900fThen21()
	}
}
func (__ractx *_ra138900fCtx) _ra138900fCond24() bool {
	return __ractx.v3[1].Writes || len(__ractx.v3[1].Effects) != 0
}
func (__ractx *_ra138900fCtx) _ra138900fStep26() {
	__ractx.v0.Fatalf("second stage = %+v", __ractx.v3[1])
}
func (__ractx *_ra138900fCtx) _ra138900fThen25() {
	__ractx._ra138900fStep26()
}
func (__ractx *_ra138900fCtx) _ra138900fIf23() {
	if __ractx._ra138900fCond24() {
		__ractx._ra138900fThen25()
	}
}
func (__ractx *_ra138900fCtx) _ra138900fRangeValue28() {
	__ractx.t6 = __ractx.v3
}
func (__ractx *_ra138900fCtx) _ra138900fCond31() bool {
	return __ractx.v4.UserID != "user-42"
}
func (__ractx *_ra138900fCtx) _ra138900fStep33() {
	__ractx.v0.Fatalf("stage %d lost user_id", __ractx.v4.Index)
}
func (__ractx *_ra138900fCtx) _ra138900fThen32() {
	__ractx._ra138900fStep33()
}
func (__ractx *_ra138900fCtx) _ra138900fIf30() {
	if __ractx._ra138900fCond31() {
		__ractx._ra138900fThen32()
	}
}
func (__ractx *_ra138900fCtx) _ra138900fLoop29() {
	__ractx._ra138900fIf30()
}
func (__ractx *_ra138900fCtx) _ra138900fRange27() {
	__ractx._ra138900fRangeValue28()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra138900fRunLoop(1, func() {
			__ractx._ra138900fLoop29()
		}) {
			return
		}
	}
}
func (__ractx *_ra138900fCtx) _ra138900fCond35() bool {
	return len(__ractx.v1.Digest()) != 64
}
func (__ractx *_ra138900fCtx) _ra138900fStep37() {
	__ractx.v0.Fatalf("digest = %q", __ractx.v1.Digest())
}
func (__ractx *_ra138900fCtx) _ra138900fThen36() {
	__ractx._ra138900fStep37()
}
func (__ractx *_ra138900fCtx) _ra138900fIf34() {
	if __ractx._ra138900fCond35() {
		__ractx._ra138900fThen36()
	}
}
func (__ractx *_ra138900fCtx) execute() {
	__ractx._ra138900fStep1()
	__ractx._ra138900fIf2()
	__ractx._ra138900fIf6()
	__ractx._ra138900fStep10()
	__ractx._ra138900fIf11()
	__ractx._ra138900fIf15()
	__ractx._ra138900fIf19()
	__ractx._ra138900fIf23()
	__ractx._ra138900fRange27()
	__ractx._ra138900fIf34()
}
