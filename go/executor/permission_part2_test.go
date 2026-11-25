package executor

import "reassay/perm"

func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step17() {
	__ractx.v3 = true
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Then16() {
	__ractx._ra1a2db9Step17()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9If14() {
	if __ractx._ra1a2db9Cond15() {
		__ractx._ra1a2db9Then16()
	}
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Loop13() {
	__ractx._ra1a2db9If14()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Range11() {
	__ractx._ra1a2db9RangeValue12()
	for _, __ractx.v4 = range __ractx.t8 {
		if _ra1a2db9RunLoop(1, func() {
			__ractx._ra1a2db9Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Cond19() bool {
	return !__ractx.v3
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step21() {
	__ractx.v0.Fatalf("the root local capability should include the delegate kind: %v", __ractx.v1.Kinds())
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Then20() {
	__ractx._ra1a2db9Step21()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9If18() {
	if __ractx._ra1a2db9Cond19() {
		__ractx._ra1a2db9Then20()
	}
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Cond23() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9IfInit24() {
	__ractx.v5 = __ractx.v1.Allows(perm.KindDelegate, perm.Scope{SessionID: "s1"})
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step26() {
	__ractx.v0.Fatalf("the root local capability should allow delegation within this session: %v", __ractx.v5)
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Then25() {
	__ractx._ra1a2db9Step26()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9If22() {
	__ractx._ra1a2db9IfInit24()
	if __ractx._ra1a2db9Cond23() {
		__ractx._ra1a2db9Then25()
	}
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Cond28() bool {
	return __ractx.v6 == nil
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9IfInit29() {
	__ractx.v6 = __ractx.v1.Allows(perm.KindDelegate, perm.Scope{SessionID: "s2"})
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step31() {
	__ractx.v0.Fatal("the root local capability must not allow other sessions")
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Then30() {
	__ractx._ra1a2db9Step31()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9If27() {
	__ractx._ra1a2db9IfInit29()
	if __ractx._ra1a2db9Cond28() {
		__ractx._ra1a2db9Then30()
	}
}
func (__ractx *_ra1a2db9Ctx) execute() {
	__ractx._ra1a2db9Step1()
	__ractx._ra1a2db9If2()
	__ractx._ra1a2db9If6()
	__ractx._ra1a2db9Step10()
	__ractx._ra1a2db9Range11()
	__ractx._ra1a2db9If18()
	__ractx._ra1a2db9If22()
	__ractx._ra1a2db9If27()
}
