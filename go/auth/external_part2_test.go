package auth_test

import "reassay/auth"

func (__ractx *_ra9431a692Ctx) _ra9431a692If11() {
	if __ractx._ra9431a692Cond12() {
		__ractx._ra9431a692Then13()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond16() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra9431a692Ctx) _ra9431a692IfInit17() {
	__ractx.v5 = __ractx.v3.AllowsRead("src/a/b.go")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step19() {
	__ractx.v0.Fatalf("should allow reading src/a/b.go: %v", __ractx.v5)
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then18() {
	__ractx._ra9431a692Step19()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If15() {
	__ractx._ra9431a692IfInit17()
	if __ractx._ra9431a692Cond16() {
		__ractx._ra9431a692Then18()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond21() bool {
	return __ractx.v6 == nil
}
func (__ractx *_ra9431a692Ctx) _ra9431a692IfInit22() {
	__ractx.v6 = __ractx.v3.AllowsRead("src/b.go")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step24() {
	__ractx.v0.Fatal("paths outside the session must not be allowed")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then23() {
	__ractx._ra9431a692Step24()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If20() {
	__ractx._ra9431a692IfInit22()
	if __ractx._ra9431a692Cond21() {
		__ractx._ra9431a692Then23()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond26() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra9431a692Ctx) _ra9431a692IfInit27() {
	__ractx.v7 = __ractx.v3.AllowsWrite("out/a.txt")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step29() {
	__ractx.v0.Fatal("narrowed has no write permission and must not allow writes")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then28() {
	__ractx._ra9431a692Step29()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If25() {
	__ractx._ra9431a692IfInit27()
	if __ractx._ra9431a692Cond26() {
		__ractx._ra9431a692Then28()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond31() bool {
	return __ractx.v8 == nil
}
func (__ractx *_ra9431a692Ctx) _ra9431a692IfInit32() {
	_, __ractx.v8 = auth.Attenuate(__ractx.v3, __ractx.v1)
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step34() {
	__ractx.v0.Fatal("Attenuate must not allow widening rights")
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then33() {
	__ractx._ra9431a692Step34()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If30() {
	__ractx._ra9431a692IfInit32()
	if __ractx._ra9431a692Cond31() {
		__ractx._ra9431a692Then33()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond36() bool {
	return __ractx.v9 == nil
}
