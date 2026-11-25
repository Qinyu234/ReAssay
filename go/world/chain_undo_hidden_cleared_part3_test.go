package world

import "path/filepath"

func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then39() {
	__ractx._ra207e03d4Step40()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If37() {
	if __ractx._ra207e03d4Cond38() {
		__ractx._ra207e03d4Then39()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step41() {
	__ractx.v11 = filepath.Join(__ractx.v1.State(), "hidden", "p")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond43() bool {
	return __ractx.v1.IsHidden("p")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step45() {
	__ractx.v0.Fatal("test setup failed: after the rewrite, p should no longer be in the hidden set")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then44() {
	__ractx._ra207e03d4Step45()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If42() {
	if __ractx._ra207e03d4Cond43() {
		__ractx._ra207e03d4Then44()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond47() bool {
	return __ractx.v12 == nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4IfInit48() {
	_, __ractx.v12 = __ractx.v2.UndoN(__ractx.v1, 3)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step50() {
	__ractx.v0.Fatal("the third inverse is not applicable but the undo succeeded")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then49() {
	__ractx._ra207e03d4Step50()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If46() {
	__ractx._ra207e03d4IfInit48()
	if __ractx._ra207e03d4Cond47() {
		__ractx._ra207e03d4Then49()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step51() {
	__ractx.v13, __ractx.v3 = __ractx.v1.snapshot()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond53() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step55() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then54() {
	__ractx._ra207e03d4Step55()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If52() {
	if __ractx._ra207e03d4Cond53() {
		__ractx._ra207e03d4Then54()
	}
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step56() {
	assertSnapshotsEqual(__ractx.v0, __ractx.v1, __ractx.v10,
		__ractx.v13, "the world differs after rollback from before the undo")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Cond58() bool {
	return __ractx.v1.IsHidden("p")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step60() {
	__ractx.v0.Fatal("rollback invented a hidden marker for p")
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4Then59() {
	__ractx._ra207e03d4Step60()
}
func (__ractx *_ra207e03d4Ctx) _ra207e03d4If57() {
	if __ractx._ra207e03d4Cond58() {
		__ractx._ra207e03d4Then59()
	}
}
