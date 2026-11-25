package bash

func (__ractx *_ra149ec09aCtx) _ra149ec09aCond19() bool {
	return __ractx.v1[2].leave != __ractx.v1[0].enters[0]
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep21() {
	__ractx.v0.Fatal("marker and entry do not share the scope")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen20() {
	__ractx._ra149ec09aStep21()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf18() {
	if __ractx._ra149ec09aCond19() {
		__ractx._ra149ec09aThen20()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond23() bool {
	return __ractx.v1[0].scope != __ractx.v1[1].scope || __ractx.v1[0].scope == nil
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep25() {
	__ractx.v0.Fatal("inner atoms do not share the scope")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen24() {
	__ractx._ra149ec09aStep25()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf22() {
	if __ractx._ra149ec09aCond23() {
		__ractx._ra149ec09aThen24()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond27() bool {
	return __ractx.v1[2].scope != nil
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep29() {
	__ractx.v0.Fatal("the marker should report to the outer scope")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen28() {
	__ractx._ra149ec09aStep29()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf26() {
	if __ractx._ra149ec09aCond27() {
		__ractx._ra149ec09aThen28()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond31() bool {
	return __ractx.v1[2].Write()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep33() {
	__ractx.v0.Fatal("the marker must be read-only")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen32() {
	__ractx._ra149ec09aStep33()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf30() {
	if __ractx._ra149ec09aCond31() {
		__ractx._ra149ec09aThen32()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond35() bool {
	return __ractx.v1[2].Text != ")"
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep37() {
	__ractx.v0.Fatalf("marker text = %q", __ractx.v1[2].Text)
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen36() {
	__ractx._ra149ec09aStep37()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf34() {
	if __ractx._ra149ec09aCond35() {
		__ractx._ra149ec09aThen36()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond39() bool {
	return !__ractx.v1[0].enters[0].subshell
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep41() {
	__ractx.v0.Fatal("( ) should be a subshell")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen40() {
	__ractx._ra149ec09aStep41()
}
