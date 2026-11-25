package world

func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond19() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step21() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then20() {
	__ractx._ra88d796a8Step21()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If18() {
	if __ractx._ra88d796a8Cond19() {
		__ractx._ra88d796a8Then20()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond23() bool {
	return string(__ractx.v7) != "first\n"
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step25() {
	__ractx.v0.Fatalf("append to an empty file = %q, want %q", __ractx.v7, "first\n")
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then24() {
	__ractx._ra88d796a8Step25()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If22() {
	if __ractx._ra88d796a8Cond23() {
		__ractx._ra88d796a8Then24()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8IfInit28() {
	__ractx.v8 = __ractx.v4.Apply(__ractx.v1)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step30() {
	__ractx.v0.Fatalf("apply inverse: %v", __ractx.v8)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then29() {
	__ractx._ra88d796a8Step30()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If26() {
	__ractx._ra88d796a8IfInit28()
	if __ractx._ra88d796a8Cond27() {
		__ractx._ra88d796a8Then29()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step31() {
	__ractx.v7, __ractx.v5 = __ractx.v1.ReadBytes("empty.txt")
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond33() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step35() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then34() {
	__ractx._ra88d796a8Step35()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If32() {
	if __ractx._ra88d796a8Cond33() {
		__ractx._ra88d796a8Then34()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond37() bool {
	return len(__ractx.v7) != 0
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step39() {
	__ractx.v0.Fatalf("after undoing append = %q, want an empty file", __ractx.v7)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then38() {
	__ractx._ra88d796a8Step39()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If36() {
	if __ractx._ra88d796a8Cond37() {
		__ractx._ra88d796a8Then38()
	}
}
