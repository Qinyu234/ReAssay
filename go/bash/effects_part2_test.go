package bash

import (
	"context"
	"reassay/world"
)

func (__ractx *_raf82e4b8Ctx) _raf82e4b8If7() {
	__ractx._raf82e4b8IfInit9()
	if __ractx._raf82e4b8Cond8() {
		__ractx._raf82e4b8Then10()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step12() {
	runGit(__ractx.v0, __ractx.v1.Root(), "add", "b.txt")
	__ractx.v5 = []string{"git", "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-m", "two"}
	_, __ractx.v6, __ractx.v7, __ractx.v2 = runExternal(context.Background(), __ractx.v1, "", testMount(), __ractx.v5, nil)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond14() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step16() {
	__ractx.v0.Fatalf("git commit failed: %v", __ractx.v2)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then15() {
	__ractx._raf82e4b8Step16()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If13() {
	if __ractx._raf82e4b8Cond14() {
		__ractx._raf82e4b8Then15()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond18() bool {
	return __ractx.v6 != 0
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step20() {
	__ractx.v0.Fatalf("git commit exit = %d", __ractx.v6)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then19() {
	__ractx._raf82e4b8Step20()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If17() {
	if __ractx._raf82e4b8Cond18() {
		__ractx._raf82e4b8Then19()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond22() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step24() {
	__ractx.v0.Fatalf("got %d instruction pairs, want exactly one effect record: %+v", len(__ractx.v7), __ractx.v7)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then23() {
	__ractx._raf82e4b8Step24()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If21() {
	if __ractx._raf82e4b8Cond22() {
		__ractx._raf82e4b8Then23()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step25() {
	__ractx.v8 = __ractx.v7[0].Forward
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond27() bool {
	return __ractx.v8.Kind != world.KindExtEffect
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step29() {
	__ractx.v0.Fatalf("forward kind = %s, want %s", __ractx.v8.Kind, world.KindExtEffect)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then28() {
	__ractx._raf82e4b8Step29()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If26() {
	if __ractx._raf82e4b8Cond27() {
		__ractx._raf82e4b8Then28()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond31() bool {
	return __ractx.v7[0].Inverse.Kind != world.KindExtEffectUndo
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step33() {
	__ractx.v0.Fatalf("inverse kind = %s, want %s", __ractx.v7[0].Inverse.Kind, world.KindExtEffectUndo)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then32() {
	__ractx._raf82e4b8Step33()
}
