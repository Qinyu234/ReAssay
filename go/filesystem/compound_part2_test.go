package filesystem

func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep20() {
	__ractx.v0.Fatal("|| ran after a negated failure became success")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen19() {
	__ractx._ra39e3cbbfStep20()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf16() {
	__ractx._ra39e3cbbfIfInit18()
	if __ractx._ra39e3cbbfCond17() {
		__ractx._ra39e3cbbfThen19()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep21() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "! cat a.txt || echo fallback > fallback.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond23() bool {
	return __ractx.v3.Exit != 0
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep25() {
	__ractx.v0.Fatalf("exit = %d", __ractx.v3.Exit)
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen24() {
	__ractx._ra39e3cbbfStep25()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf22() {
	if __ractx._ra39e3cbbfCond23() {
		__ractx._ra39e3cbbfThen24()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond27() bool {
	return __ractx.v8 != nil || __ractx.v7 != "fallback\n"
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIfInit28() {
	__ractx.v7, __ractx.v8 = __ractx.v2.Read("fallback.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep30() {
	__ractx.v0.Fatalf("fallback.txt = %q, %v", __ractx.v7, __ractx.v8)
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen29() {
	__ractx._ra39e3cbbfStep30()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf26() {
	__ractx._ra39e3cbbfIfInit28()
	if __ractx._ra39e3cbbfCond27() {
		__ractx._ra39e3cbbfThen29()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep31() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "! cat a.txt && echo after > after.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond33() bool {
	return __ractx.v3.Exit == 0
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep35() {
	__ractx.v0.Fatal("negated success should fail the call")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen34() {
	__ractx._ra39e3cbbfStep35()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf32() {
	if __ractx._ra39e3cbbfCond33() {
		__ractx._ra39e3cbbfThen34()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond37() bool {
	return __ractx.v9
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIfInit38() {
	__ractx.v9, _ = __ractx.v2.ExistsFile("after.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep40() {
	__ractx.v0.Fatal("&& ran after a negated success")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen39() {
	__ractx._ra39e3cbbfStep40()
}
