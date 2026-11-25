package world

func (__ractx *_ra66d80155Ctx) _ra66d80155Step20() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then19() {
	__ractx._ra66d80155Step20()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If16() {
	__ractx._ra66d80155IfInit18()
	if __ractx._ra66d80155Cond17() {
		__ractx._ra66d80155Then19()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155IfInit23() {
	_, __ractx.v7 = __ractx.v2.Undo(__ractx.v1)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step25() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v7)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then24() {
	__ractx._ra66d80155Step25()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If21() {
	__ractx._ra66d80155IfInit23()
	if __ractx._ra66d80155Cond22() {
		__ractx._ra66d80155Then24()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step26() {
	__ractx.v8, __ractx.v3 = __ractx.v1.Read("a.txt")
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then29() {
	__ractx._ra66d80155Step30()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If27() {
	if __ractx._ra66d80155Cond28() {
		__ractx._ra66d80155Then29()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond32() bool {
	return __ractx.v8 != "original\n"
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step34() {
	__ractx.v0.Fatalf("restored %q", __ractx.v8)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then33() {
	__ractx._ra66d80155Step34()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If31() {
	if __ractx._ra66d80155Cond32() {
		__ractx._ra66d80155Then33()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond36() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155IfInit37() {
	__ractx.v9 = __ractx.v2.Verify()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step39() {
	__ractx.v0.Fatalf("verify after undo: %v", __ractx.v9)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then38() {
	__ractx._ra66d80155Step39()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If35() {
	__ractx._ra66d80155IfInit37()
	if __ractx._ra66d80155Cond36() {
		__ractx._ra66d80155Then38()
	}
}
