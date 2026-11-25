package bash

func (__ractx *_ra9726480aCtx) _ra9726480aStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen4() {
	__ractx._ra9726480aStep5()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf2() {
	if __ractx._ra9726480aCond3() {
		__ractx._ra9726480aThen4()
	}
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond7() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9726480aCtx) _ra9726480aIfInit8() {
	__ractx.v3 = __ractx.v1.WriteBytes("src", []byte("x"))
}
func (__ractx *_ra9726480aCtx) _ra9726480aStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen9() {
	__ractx._ra9726480aStep10()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf6() {
	__ractx._ra9726480aIfInit8()
	if __ractx._ra9726480aCond7() {
		__ractx._ra9726480aThen9()
	}
}
func (__ractx *_ra9726480aCtx) _ra9726480aStep11() {
	__ractx.v4, __ractx.v5, __ractx.v2 = runOne(__ractx.v0, __ractx.v1, "cp src a/dst")
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond13() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra9726480aCtx) _ra9726480aStep15() {
	__ractx.v0.Fatal("cp succeeded with a missing target parent directory")
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen14() {
	__ractx._ra9726480aStep15()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf12() {
	if __ractx._ra9726480aCond13() {
		__ractx._ra9726480aThen14()
	}
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond17() bool {
	return __ractx.v4 != 1
}
func (__ractx *_ra9726480aCtx) _ra9726480aStep19() {
	__ractx.v0.Fatalf("exit = %d, want 1", __ractx.v4)
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen18() {
	__ractx._ra9726480aStep19()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf16() {
	if __ractx._ra9726480aCond17() {
		__ractx._ra9726480aThen18()
	}
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond21() bool {
	return len(__ractx.v5) != 0
}
func (__ractx *_ra9726480aCtx) _ra9726480aStep23() {
	__ractx.v0.Fatalf("a failed command must not produce instructions: %v", __ractx.v5)
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen22() {
	__ractx._ra9726480aStep23()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf20() {
	if __ractx._ra9726480aCond21() {
		__ractx._ra9726480aThen22()
	}
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond25() bool {
	return __ractx.v6
}
func (__ractx *_ra9726480aCtx) _ra9726480aIfInit26() {
	__ractx.v6, _ = __ractx.v1.IsDir("a")
}
