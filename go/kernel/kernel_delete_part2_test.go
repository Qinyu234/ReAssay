package kernel

import "reassay/world"

func (__ractx *_ra4330907fCtx) _ra4330907fStep20() {
	__ractx.v0.Fatalf("still readable after deletion: %v %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen19() {
	__ractx._ra4330907fStep20()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf16() {
	__ractx._ra4330907fIfInit18()
	if __ractx._ra4330907fCond17() {
		__ractx._ra4330907fThen19()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond22() bool {
	return !__ractx.v1.World().IsHidden("a.txt")
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep24() {
	__ractx.v0.Fatal("the deleted file is not in the hidden area")
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen23() {
	__ractx._ra4330907fStep24()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf21() {
	if __ractx._ra4330907fCond22() {
		__ractx._ra4330907fThen23()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep25() {
	__ractx.v7, __ractx.v4 = __ractx.v1.Chain().Records()
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond27() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep29() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen28() {
	__ractx._ra4330907fStep29()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf26() {
	if __ractx._ra4330907fCond27() {
		__ractx._ra4330907fThen28()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep30() {
	__ractx.v8 = __ractx.v7[len(__ractx.v7)-1].Pairs[0]
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond32() bool {
	return __ractx.v8.Forward.Kind != world.KindRm
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep34() {
	__ractx.v0.Fatalf("forward = %s, want %s", __ractx.v8.Forward.Kind, world.KindRm)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen33() {
	__ractx._ra4330907fStep34()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf31() {
	if __ractx._ra4330907fCond32() {
		__ractx._ra4330907fThen33()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond36() bool {
	return _raAny(func() bool {
		return __ractx.v8.Inverse.Kind != world.KindRmUndo
	}, func() bool {
		return __ractx.v8.Inverse.Path != "a.txt"
	}, func() bool {
		return len(__ractx.v8.Inverse.Pre) == 0
	})
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep38() {
	__ractx.v0.Fatalf("inverse is not a recoverable rm_undo: %+v", __ractx.v8.Inverse)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen37() {
	__ractx._ra4330907fStep38()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf35() {
	if __ractx._ra4330907fCond36() {
		__ractx._ra4330907fThen37()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond40() bool {
	return __ractx.v9 != nil
}
