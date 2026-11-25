package bash

func (__ractx *_ra59407b54Ctx) _ra59407b54Step10() {
	__ractx.v0.Fatal("touch succeeded with a missing parent directory")
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Then9() {
	__ractx._ra59407b54Step10()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54If7() {
	if __ractx._ra59407b54Cond8() {
		__ractx._ra59407b54Then9()
	}
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Cond12() bool {
	return __ractx.v3 != 1
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Step14() {
	__ractx.v0.Fatalf("exit = %d, want 1", __ractx.v3)
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Then13() {
	__ractx._ra59407b54Step14()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54If11() {
	if __ractx._ra59407b54Cond12() {
		__ractx._ra59407b54Then13()
	}
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Cond16() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Step18() {
	__ractx.v0.Fatalf("a failed command must not produce instructions: %v", __ractx.v4)
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Then17() {
	__ractx._ra59407b54Step18()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54If15() {
	if __ractx._ra59407b54Cond16() {
		__ractx._ra59407b54Then17()
	}
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Cond20() bool {
	return __ractx.v5
}
func (__ractx *_ra59407b54Ctx) _ra59407b54IfInit21() {
	__ractx.v5, _ = __ractx.v1.IsDir("a")
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Step23() {
	__ractx.v0.Fatal("touch created parent directory a/")
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Then22() {
	__ractx._ra59407b54Step23()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54If19() {
	__ractx._ra59407b54IfInit21()
	if __ractx._ra59407b54Cond20() {
		__ractx._ra59407b54Then22()
	}
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Cond25() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra59407b54Ctx) _ra59407b54IfInit26() {
	__ractx.v6, _ = __ractx.v1.List()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Step28() {
	__ractx.v0.Fatalf("world gained entries: %v", __ractx.v6)
}
func (__ractx *_ra59407b54Ctx) _ra59407b54Then27() {
	__ractx._ra59407b54Step28()
}
func (__ractx *_ra59407b54Ctx) _ra59407b54If24() {
	__ractx._ra59407b54IfInit26()
	if __ractx._ra59407b54Cond25() {
		__ractx._ra59407b54Then27()
	}
}
