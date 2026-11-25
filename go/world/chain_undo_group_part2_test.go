package world

func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step19() {
	__ractx.v0.Fatal("the g2 file should be gone")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then18() {
	__ractx._ra85a67d87Step19()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If15() {
	__ractx._ra85a67d87IfInit17()
	if __ractx._ra85a67d87Cond16() {
		__ractx._ra85a67d87Then18()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond21() bool {
	return !__ractx.v6
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87IfInit22() {
	__ractx.v6, _ = __ractx.v1.ExistsFile("a.txt")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step24() {
	__ractx.v0.Fatal("the g1 file should be untouched")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then23() {
	__ractx._ra85a67d87Step24()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If20() {
	__ractx._ra85a67d87IfInit22()
	if __ractx._ra85a67d87Cond21() {
		__ractx._ra85a67d87Then23()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step25() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "c.txt", "c2", "g3")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "d.txt", "d", "g3")
	__ractx.v4, __ractx.v3 = __ractx.v2.UndoGroup(__ractx.v1, "g3")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond27() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step29() {
	__ractx.v0.Fatalf("UndoGroup g3: %v", __ractx.v3)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then28() {
	__ractx._ra85a67d87Step29()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If26() {
	if __ractx._ra85a67d87Cond27() {
		__ractx._ra85a67d87Then28()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond31() bool {
	return __ractx.v4 != 2
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step33() {
	__ractx.v0.Fatalf("undo g3 count = %d", __ractx.v4)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then32() {
	__ractx._ra85a67d87Step33()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If30() {
	if __ractx._ra85a67d87Cond31() {
		__ractx._ra85a67d87Then32()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87RangeValue35() {
	__ractx.t11 = []string{"c.txt", "d.txt"}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond38() bool {
	return __ractx.v8
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87IfInit39() {
	__ractx.v8, _ = __ractx.v1.ExistsFile(__ractx.v7)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step41() {
	__ractx.v0.Fatalf("%s should be gone", __ractx.v7)
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then40() {
	__ractx._ra85a67d87Step41()
}
