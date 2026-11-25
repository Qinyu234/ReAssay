package bash

import "context"

func (__ractx *_ra394ef510Ctx) _ra394ef510If11() {
	__ractx._ra394ef510IfInit13()
	if __ractx._ra394ef510Cond12() {
		__ractx._ra394ef510Then14()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step16() {
	__ractx.v5, __ractx.v2 = __ractx.v3.Head()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond18() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step20() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then19() {
	__ractx._ra394ef510Step20()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If17() {
	if __ractx._ra394ef510Cond18() {
		__ractx._ra394ef510Then19()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step21() {
	__ractx.v6 = stubFingerprints(__ractx.v0, "AAAAAAAA", "BBBBBBBB")
	_, __ractx.v7, __ractx.v8, __ractx.v2 = runExternal(context.Background(),
		__ractx.v1, "", testMount(), []string{"go", "version"}, nil)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond23() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step25() {
	__ractx.v0.Fatal("state fingerprint changed but the external program was not rejected")
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then24() {
	__ractx._ra394ef510Step25()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If22() {
	if __ractx._ra394ef510Cond23() {
		__ractx._ra394ef510Then24()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond27() bool {
	return *__ractx.v6 != 2
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step29() {
	__ractx.v0.Fatalf("fingerprint computed %d times, want once before and once after the run", *__ractx.v6)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then28() {
	__ractx._ra394ef510Step29()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If26() {
	if __ractx._ra394ef510Cond27() {
		__ractx._ra394ef510Then28()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond31() bool {
	return len(__ractx.v8) != 0
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step33() {
	__ractx.v0.Fatalf("the rejected external program still produced %d instruction pairs", len(__ractx.v8))
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then32() {
	__ractx._ra394ef510Step33()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If30() {
	if __ractx._ra394ef510Cond31() {
		__ractx._ra394ef510Then32()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond35() bool {
	return __ractx.v7 != 1
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step37() {
	__ractx.v0.Fatalf("exit = %d, want 1", __ractx.v7)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then36() {
	__ractx._ra394ef510Step37()
}
