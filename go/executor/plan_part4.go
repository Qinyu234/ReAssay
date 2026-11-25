package executor

import (
	"reassay/perm"
	"reassay/reversibility"
	"reassay/world"
)

func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step17() {
	__ractx.v7 = world.KindSplice
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Then16() {
	__ractx._ra13f44d29Step17()
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29If14() {
	if __ractx._ra13f44d29Cond15() {
		__ractx._ra13f44d29Then16()
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step18() {
	applyPlan(__ractx.v0, reversibility.Analyze([]world.Op{{Kind: __ractx.v7, Path: __ractx.v5.Path}}))
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Cond20() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29IfInit21() {
	__ractx.v8 = __ractx.v1.AllowsWrite(__ractx.v5.Path)
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Then22() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, __ractx.v8.Error())
		panic(_ra13f44d29Return)
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29If19() {
	__ractx._ra13f44d29IfInit21()
	if __ractx._ra13f44d29Cond20() {
		__ractx._ra13f44d29Then22()
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Then10() {
	__ractx._ra13f44d29Step11()
	__ractx._ra13f44d29Step12()
	__ractx._ra13f44d29Step13()
	__ractx._ra13f44d29If14()
	__ractx._ra13f44d29Step18()
	__ractx._ra13f44d29If19()
	{
		__ractx.t4 = *__ractx.v0
		panic(_ra13f44d29Return)
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29If8() {
	if __ractx._ra13f44d29Cond9() {
		__ractx._ra13f44d29Then10()
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step23() {
	__ractx.v0.Kind = string(perm.KindRead)
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step24() {
	__ractx.v0.Path = __ractx.v5.Path
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step25() {
	__ractx.v0.Reversibility = classReversible
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Cond27() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29IfInit28() {
	__ractx.v9 = __ractx.v1.AllowsRead(__ractx.v5.Path)
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Then29() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, __ractx.v9.Error())
		panic(_ra13f44d29Return)
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29If26() {
	__ractx._ra13f44d29IfInit28()
	if __ractx._ra13f44d29Cond27() {
		__ractx._ra13f44d29Then29()
	}
}
