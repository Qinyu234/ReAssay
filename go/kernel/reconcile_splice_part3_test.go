package kernel

import "reassay/world"

func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen39() {
	__ractx._ra1a46dc6dStep40()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf37() {
	if __ractx._ra1a46dc6dCond38() {
		__ractx._ra1a46dc6dThen39()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond42() bool {
	return __ractx.v10.Stamp == ""
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep44() {
	__ractx.v0.Fatal("reconcile record has no logical stamp")
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen43() {
	__ractx._ra1a46dc6dStep44()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf41() {
	if __ractx._ra1a46dc6dCond42() {
		__ractx._ra1a46dc6dThen43()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond46() bool {
	return __ractx.v11 != world.KindSplice
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIfInit47() {
	__ractx.v11 = __ractx.v10.Pairs[0].Forward.Kind
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep49() {
	__ractx.v0.Fatalf("forward instruction = %s, want %s", __ractx.v11, world.KindSplice)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen48() {
	__ractx._ra1a46dc6dStep49()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf45() {
	__ractx._ra1a46dc6dIfInit47()
	if __ractx._ra1a46dc6dCond46() {
		__ractx._ra1a46dc6dThen48()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond51() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIfInit52() {
	_, __ractx.v12 = __ractx.v1.Chain().Undo(__ractx.v1.World())
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep54() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v12)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen53() {
	__ractx._ra1a46dc6dStep54()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf50() {
	__ractx._ra1a46dc6dIfInit52()
	if __ractx._ra1a46dc6dCond51() {
		__ractx._ra1a46dc6dThen53()
	}
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dCond56() bool {
	return __ractx.v13 != string(__ractx.v2)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIfInit57() {
	__ractx.v13 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dStep59() {
	__ractx.v0.Fatalf("content after undo = %q, want %q", __ractx.v13, __ractx.v2)
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dThen58() {
	__ractx._ra1a46dc6dStep59()
}
func (__ractx *_ra1a46dc6dCtx) _ra1a46dc6dIf55() {
	__ractx._ra1a46dc6dIfInit57()
	if __ractx._ra1a46dc6dCond56() {
		__ractx._ra1a46dc6dThen58()
	}
}
