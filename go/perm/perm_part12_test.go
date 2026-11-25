package perm

func (__ractx *_ra164738baCtx) _ra164738baStep12() {
	__ractx.v0.Fatalf("digest is not hexadecimal: %v", __ractx.v4)
}
func (__ractx *_ra164738baCtx) _ra164738baThen11() {
	__ractx._ra164738baStep12()
}
func (__ractx *_ra164738baCtx) _ra164738baIf8() {
	__ractx._ra164738baIfInit10()
	if __ractx._ra164738baCond9() {
		__ractx._ra164738baThen11()
	}
}
func (__ractx *_ra164738baCtx) _ra164738baCond14() bool {
	return __ractx.v3 != __ractx.v2.Digest()
}
func (__ractx *_ra164738baCtx) _ra164738baStep16() {
	__ractx.v0.Fatal("capabilities with the same semantics should have the same digest")
}
func (__ractx *_ra164738baCtx) _ra164738baThen15() {
	__ractx._ra164738baStep16()
}
func (__ractx *_ra164738baCtx) _ra164738baIf13() {
	if __ractx._ra164738baCond14() {
		__ractx._ra164738baThen15()
	}
}
func (__ractx *_ra164738baCtx) _ra164738baStep17() {
	__ractx.v5 = testOptions()
}
func (__ractx *_ra164738baCtx) _ra164738baStep18() {
	__ractx.v5.Kinds = []Kind{KindExecute, KindRead, KindWrite}
}
func (__ractx *_ra164738baCtx) _ra164738baStep19() {
	__ractx.v5.Read = []string{"src/**"}
}
func (__ractx *_ra164738baCtx) _ra164738baCond21() bool {
	return __ractx.v6 != __ractx.v3
}
func (__ractx *_ra164738baCtx) _ra164738baIfInit22() {
	__ractx.v6 = mustGrant(__ractx.v0, __ractx.v5).Digest()
}
func (__ractx *_ra164738baCtx) _ra164738baStep24() {
	__ractx.v0.Fatal("kind order should not change the digest")
}
func (__ractx *_ra164738baCtx) _ra164738baThen23() {
	__ractx._ra164738baStep24()
}
func (__ractx *_ra164738baCtx) _ra164738baIf20() {
	__ractx._ra164738baIfInit22()
	if __ractx._ra164738baCond21() {
		__ractx._ra164738baThen23()
	}
}
func (__ractx *_ra164738baCtx) _ra164738baStep25() {
	__ractx.v7 = testOptions()
}
func (__ractx *_ra164738baCtx) _ra164738baStep26() {
	__ractx.v7.Read = []string{"src/**"}
}
func (__ractx *_ra164738baCtx) _ra164738baStep27() {
	__ractx.v7.Write = []string{"src/**"}
}
func (__ractx *_ra164738baCtx) _ra164738baCond29() bool {
	return __ractx.v8 != __ractx.v3
}
func (__ractx *_ra164738baCtx) _ra164738baIfInit30() {
	__ractx.v8 = mustGrant(__ractx.v0, __ractx.v7).Digest()
}
func (__ractx *_ra164738baCtx) _ra164738baStep32() {
	__ractx.v0.Fatal("path pattern order should not change the digest")
}
func (__ractx *_ra164738baCtx) _ra164738baThen31() {
	__ractx._ra164738baStep32()
}
func (__ractx *_ra164738baCtx) _ra164738baIf28() {
	__ractx._ra164738baIfInit30()
	if __ractx._ra164738baCond29() {
		__ractx._ra164738baThen31()
	}
}
