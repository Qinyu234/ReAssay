package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_raf82e4b8Ctx) _raf82e4b8If30() {
	if __ractx._raf82e4b8Cond31() {
		__ractx._raf82e4b8Then32()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step34() {
	__ractx.v9, __ractx.v2 = world.ParseEffect(__ractx.v8)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond36() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step38() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then37() {
	__ractx._raf82e4b8Step38()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If35() {
	if __ractx._raf82e4b8Cond36() {
		__ractx._raf82e4b8Then37()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond40() bool {
	return __ractx.v9.Tier != 1 || __ractx.v9.Resource != "git"
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step42() {
	__ractx.v0.Fatalf("effect = %+v, want a tier 1 git effect", __ractx.v9)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then41() {
	__ractx._raf82e4b8Step42()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If39() {
	if __ractx._raf82e4b8Cond40() {
		__ractx._raf82e4b8Then41()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond44() bool {
	return __ractx.v9.Before != __ractx.v3
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step46() {
	__ractx.v0.Fatalf("Before = %q, want old HEAD %q", __ractx.v9.Before, __ractx.v3)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then45() {
	__ractx._raf82e4b8Step46()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If43() {
	if __ractx._raf82e4b8Cond44() {
		__ractx._raf82e4b8Then45()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond48() bool {
	return __ractx.v9.After == __ractx.v3 || __ractx.v9.After == ""
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step50() {
	__ractx.v0.Fatalf("After = %q, HEAD should have changed after the commit", __ractx.v9.After)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then49() {
	__ractx._raf82e4b8Step50()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If47() {
	if __ractx._raf82e4b8Cond48() {
		__ractx._raf82e4b8Then49()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8RangeValue52() {
	__ractx.t12 = []string{"reset --hard", __ractx.v3}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond55() bool {
	return !strings.Contains(__ractx.v9.Compensation, __ractx.v10)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step57() {
	__ractx.v0.Fatalf("compensation command %q does not contain %q", __ractx.v9.Compensation, __ractx.v10)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then56() {
	__ractx._raf82e4b8Step57()
}
