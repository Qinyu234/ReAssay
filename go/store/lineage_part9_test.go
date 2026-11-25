package store

func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If3() {
	if __ractx._ra1e0d99a6Cond4() {
		__ractx._ra1e0d99a6Then5()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.Create(`/work/other`, "deepseek", "flash")
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then10() {
	__ractx._ra1e0d99a6Step11()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If8() {
	if __ractx._ra1e0d99a6Cond9() {
		__ractx._ra1e0d99a6Then10()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), 1)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then15() {
	__ractx._ra1e0d99a6Step16()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If13() {
	if __ractx._ra1e0d99a6Cond14() {
		__ractx._ra1e0d99a6Then15()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step17() {
	__ractx.v6, __ractx.v3 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), 1)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond19() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step21() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then20() {
	__ractx._ra1e0d99a6Step21()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If18() {
	if __ractx._ra1e0d99a6Cond19() {
		__ractx._ra1e0d99a6Then20()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step22() {
	__ractx.v7, __ractx.v3 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v2.ID(), 1)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond24() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step26() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then25() {
	__ractx._ra1e0d99a6Step26()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If23() {
	if __ractx._ra1e0d99a6Cond24() {
		__ractx._ra1e0d99a6Then25()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6IfInit29() {
	_, __ractx.v8 = __ractx.v1.CreateChild(`/work/root`, "deepseek", "flash", __ractx.v5.ID(), 2)
}
