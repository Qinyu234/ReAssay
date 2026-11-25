package bash

import "strings"

func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Cond4() bool {
	return len(__ractx.v2) != 1
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step6() {
	__ractx.v0.Fatalf("effects = %+v, want exactly one", __ractx.v2)
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Then5() {
	__ractx._ra3f1abda8Step6()
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8If3() {
	if __ractx._ra3f1abda8Cond4() {
		__ractx._ra3f1abda8Then5()
	}
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step7() {
	__ractx.v3 = __ractx.v2[0]
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Cond9() bool {
	return __ractx.v3.Tier != 2 || __ractx.v3.Resource != "net"
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step11() {
	__ractx.v0.Fatalf("effect = %+v, want a tier 2 net effect", __ractx.v3)
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Then10() {
	__ractx._ra3f1abda8Step11()
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8If8() {
	if __ractx._ra3f1abda8Cond9() {
		__ractx._ra3f1abda8Then10()
	}
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Cond13() bool {
	return __ractx.v3.Compensation != ""
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step15() {
	__ractx.v0.Fatalf("tier 2 must not have a compensation action: %q", __ractx.v3.Compensation)
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Then14() {
	__ractx._ra3f1abda8Step15()
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8If12() {
	if __ractx._ra3f1abda8Cond13() {
		__ractx._ra3f1abda8Then14()
	}
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Cond17() bool {
	return !strings.Contains(__ractx.v3.Identity, "curl")
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step19() {
	__ractx.v0.Fatalf("Identity = %q, want the original command line", __ractx.v3.Identity)
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Then18() {
	__ractx._ra3f1abda8Step19()
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8If16() {
	if __ractx._ra3f1abda8Cond17() {
		__ractx._ra3f1abda8Then18()
	}
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Cond21() bool {
	return __ractx.v3.Why == ""
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step23() {
	__ractx.v0.Fatal("tier 2 must set Why")
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Then22() {
	__ractx._ra3f1abda8Step23()
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8If20() {
	if __ractx._ra3f1abda8Cond21() {
		__ractx._ra3f1abda8Then22()
	}
}
