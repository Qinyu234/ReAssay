package world

func (__ractx *_raf45a6894Ctx) _raf45a6894If2() {
	__ractx._raf45a6894IfInit4()
	if __ractx._raf45a6894Cond3() {
		__ractx._raf45a6894Then5()
	}
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond8() bool {
	return __ractx.v3 == nil
}
func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit9() {
	__ractx.v3 = __ractx.v1.Rename("src", "a/dst")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step11() {
	__ractx.v0.Fatal("Rename succeeded when the destination parent directory is missing")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then10() {
	__ractx._raf45a6894Step11()
}
func (__ractx *_raf45a6894Ctx) _raf45a6894If7() {
	__ractx._raf45a6894IfInit9()
	if __ractx._raf45a6894Cond8() {
		__ractx._raf45a6894Then10()
	}
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond13() bool {
	return __ractx.v4
}
func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit14() {
	__ractx.v4, _ = __ractx.v1.IsDir("a")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step16() {
	__ractx.v0.Fatal("Rename created the parent directory a/")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then15() {
	__ractx._raf45a6894Step16()
}
func (__ractx *_raf45a6894Ctx) _raf45a6894If12() {
	__ractx._raf45a6894IfInit14()
	if __ractx._raf45a6894Cond13() {
		__ractx._raf45a6894Then15()
	}
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond18() bool {
	return __ractx.v6 != nil || __ractx.v5 != "x"
}
func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit19() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Read("src")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step21() {
	__ractx.v0.Fatalf("source file was modified: %q, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then20() {
	__ractx._raf45a6894Step21()
}
func (__ractx *_raf45a6894Ctx) _raf45a6894If17() {
	__ractx._raf45a6894IfInit19()
	if __ractx._raf45a6894Cond18() {
		__ractx._raf45a6894Then20()
	}
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond23() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit24() {
	__ractx.v7 = __ractx.v1.CreateDir("a")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step26() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then25() {
	__ractx._raf45a6894Step26()
}
func (__ractx *_raf45a6894Ctx) _raf45a6894If22() {
	__ractx._raf45a6894IfInit24()
	if __ractx._raf45a6894Cond23() {
		__ractx._raf45a6894Then25()
	}
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond28() bool {
	return __ractx.v8 != nil
}
