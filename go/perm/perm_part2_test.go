package perm

func (__ractx *_ra2cea2002Ctx) _ra2cea2002If9() {
	if __ractx._ra2cea2002Cond10() {
		__ractx._ra2cea2002Then11()
	}
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Cond14() bool {
	return __ractx.v4.Scope().PathPrefix != "src/pkg"
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step16() {
	__ractx.v0.Fatalf("path scope = %q, want src/pkg", __ractx.v4.Scope().PathPrefix)
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Then15() {
	__ractx._ra2cea2002Step16()
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002If13() {
	if __ractx._ra2cea2002Cond14() {
		__ractx._ra2cea2002Then15()
	}
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002IfInit19() {
	__ractx.v6 = __ractx.v4.AllowsRead("src/pkg/main.go")
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step21() {
	__ractx.v0.Fatalf("should be readable after narrowing: %v", __ractx.v6)
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Then20() {
	__ractx._ra2cea2002Step21()
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002If17() {
	__ractx._ra2cea2002IfInit19()
	if __ractx._ra2cea2002Cond18() {
		__ractx._ra2cea2002Then20()
	}
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Cond23() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002IfInit24() {
	__ractx.v7 = __ractx.v4.AllowsRead("src/other/main.go")
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step26() {
	__ractx.v0.Fatal("should not read files outside the path scope after narrowing")
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Then25() {
	__ractx._ra2cea2002Step26()
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002If22() {
	__ractx._ra2cea2002IfInit24()
	if __ractx._ra2cea2002Cond23() {
		__ractx._ra2cea2002Then25()
	}
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Cond28() bool {
	return __ractx.v4.Digest() == __ractx.v1.Digest()
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step30() {
	__ractx.v0.Fatal("the narrowed digest should differ from the parent capability")
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Then29() {
	__ractx._ra2cea2002Step30()
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002If27() {
	if __ractx._ra2cea2002Cond28() {
		__ractx._ra2cea2002Then29()
	}
}
