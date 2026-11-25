package filesystem

func (__ractx *_ra72046939Ctx) _ra72046939Then10() {
	__ractx._ra72046939Step11()
}
func (__ractx *_ra72046939Ctx) _ra72046939If8() {
	if __ractx._ra72046939Cond9() {
		__ractx._ra72046939Then10()
	}
}
func (__ractx *_ra72046939Ctx) _ra72046939Cond13() bool {
	return __ractx.v7 != "/alice/proj/sub\n"
}
func (__ractx *_ra72046939Ctx) _ra72046939IfInit14() {
	__ractx.v7 = runScript(__ractx.v0, __ractx.v1, "cd sub && pwd").Output
}
func (__ractx *_ra72046939Ctx) _ra72046939Step16() {
	__ractx.v0.Fatalf("pwd = %q", __ractx.v7)
}
func (__ractx *_ra72046939Ctx) _ra72046939Then15() {
	__ractx._ra72046939Step16()
}
func (__ractx *_ra72046939Ctx) _ra72046939If12() {
	__ractx._ra72046939IfInit14()
	if __ractx._ra72046939Cond13() {
		__ractx._ra72046939Then15()
	}
}
func (__ractx *_ra72046939Ctx) _ra72046939Cond18() bool {
	return __ractx.v8 != "/alice/proj\n"
}
func (__ractx *_ra72046939Ctx) _ra72046939IfInit19() {
	__ractx.v8 = runScript(__ractx.v0, __ractx.v1, "pwd").Output
}
func (__ractx *_ra72046939Ctx) _ra72046939Step21() {
	__ractx.v0.Fatalf("pwd without cd = %q, want /alice/proj", __ractx.v8)
}
func (__ractx *_ra72046939Ctx) _ra72046939Then20() {
	__ractx._ra72046939Step21()
}
func (__ractx *_ra72046939Ctx) _ra72046939If17() {
	__ractx._ra72046939IfInit19()
	if __ractx._ra72046939Cond18() {
		__ractx._ra72046939Then20()
	}
}
func (__ractx *_ra72046939Ctx) _ra72046939Cond23() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra72046939Ctx) _ra72046939IfInit24() {
	_, __ractx.v9 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_ra72046939Ctx) _ra72046939Step26() {
	__ractx.v0.Fatalf("undo redirect: %v", __ractx.v9)
}
func (__ractx *_ra72046939Ctx) _ra72046939Then25() {
	__ractx._ra72046939Step26()
}
func (__ractx *_ra72046939Ctx) _ra72046939If22() {
	__ractx._ra72046939IfInit24()
	if __ractx._ra72046939Cond23() {
		__ractx._ra72046939Then25()
	}
}
func (__ractx *_ra72046939Ctx) _ra72046939Cond28() bool {
	return __ractx.v10
}
func (__ractx *_ra72046939Ctx) _ra72046939IfInit29() {
	__ractx.v10, _ = __ractx.v2.ExistsFile("sub/f.txt")
}
func (__ractx *_ra72046939Ctx) _ra72046939Step31() {
	__ractx.v0.Fatal("undo did not remove sub/f.txt")
}
func (__ractx *_ra72046939Ctx) _ra72046939Then30() {
	__ractx._ra72046939Step31()
}
func (__ractx *_ra72046939Ctx) _ra72046939If27() {
	__ractx._ra72046939IfInit29()
	if __ractx._ra72046939Cond28() {
		__ractx._ra72046939Then30()
	}
}
