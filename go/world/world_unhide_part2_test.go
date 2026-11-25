package world

func (__ractx *_ra56316087Ctx) _ra56316087Cond18() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit19() {
	__ractx.v5 = __ractx.v1.RemoveDir("a")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step21() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then20() {
	__ractx._ra56316087Step21()
}
func (__ractx *_ra56316087Ctx) _ra56316087If17() {
	__ractx._ra56316087IfInit19()
	if __ractx._ra56316087Cond18() {
		__ractx._ra56316087Then20()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond23() bool {
	return __ractx.v6 == nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit24() {
	__ractx.v6 = __ractx.v1.Unhide("a/f")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step26() {
	__ractx.v0.Fatal("Unhide succeeded when the parent directory is missing")
}
func (__ractx *_ra56316087Ctx) _ra56316087Then25() {
	__ractx._ra56316087Step26()
}
func (__ractx *_ra56316087Ctx) _ra56316087If22() {
	__ractx._ra56316087IfInit24()
	if __ractx._ra56316087Cond23() {
		__ractx._ra56316087Then25()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond28() bool {
	return __ractx.v7
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit29() {
	__ractx.v7, _ = __ractx.v1.IsDir("a")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step31() {
	__ractx.v0.Fatal("Unhide created the parent directory a/")
}
func (__ractx *_ra56316087Ctx) _ra56316087Then30() {
	__ractx._ra56316087Step31()
}
func (__ractx *_ra56316087Ctx) _ra56316087If27() {
	__ractx._ra56316087IfInit29()
	if __ractx._ra56316087Cond28() {
		__ractx._ra56316087Then30()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond33() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit34() {
	__ractx.v8 = __ractx.v1.CreateDir("a")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step36() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then35() {
	__ractx._ra56316087Step36()
}
func (__ractx *_ra56316087Ctx) _ra56316087If32() {
	__ractx._ra56316087IfInit34()
	if __ractx._ra56316087Cond33() {
		__ractx._ra56316087Then35()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond38() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit39() {
	__ractx.v9 = __ractx.v1.Unhide("a/f")
}
