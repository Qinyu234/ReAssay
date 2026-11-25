package executor

import (
	"fmt"
	"reassay/perm"
	"reassay/reversibility"
)

func (__ractx *_ra15e3049Ctx) _ra15e3049Step18() {
	__ractx.v0.Writes = true
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then17() {
	__ractx._ra15e3049Step18()
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If15() {
	if __ractx._ra15e3049Cond16() {
		__ractx._ra15e3049Then17()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Step19() {
	__ractx.v9 = append(__ractx.v9, __ractx.v10.Effects()...)
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Loop14() {
	__ractx._ra15e3049If15()
	__ractx._ra15e3049Step19()
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Range12() {
	__ractx._ra15e3049RangeValue13()
	for _, __ractx.v10 = range __ractx.t15 {
		if _ra15e3049RunLoop(1, func() {
			__ractx._ra15e3049Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Step20() {
	applyPlan(__ractx.v0, reversibility.Analyze(__ractx.v9))
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond22() bool {
	return __ractx.v0.Writes && __ractx.v11.PathPrefix != ""
}
func (__ractx *_ra15e3049Ctx) _ra15e3049IfInit23() {
	__ractx.v11 = __ractx.v1.Scope()
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then24() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0,
			fmt.Sprintf("bash write path cannot be proven within scope: capability only covers %q", __ractx.v11.PathPrefix))
		panic(_ra15e3049Return)
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If21() {
	__ractx._ra15e3049IfInit23()
	if __ractx._ra15e3049Cond22() {
		__ractx._ra15e3049Then24()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond26() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra15e3049Ctx) _ra15e3049IfInit27() {
	__ractx.v12 = __ractx.v1.Allows(perm.KindExecute, __ractx.v2)
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then28() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, __ractx.v12.Error())
		panic(_ra15e3049Return)
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If25() {
	__ractx._ra15e3049IfInit27()
	if __ractx._ra15e3049Cond26() {
		__ractx._ra15e3049Then28()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond30() bool {
	return __ractx.v0.Writes
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond33() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra15e3049Ctx) _ra15e3049IfInit34() {
	__ractx.v13 = __ractx.v1.Allows(perm.KindWrite, __ractx.v2)
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then35() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, __ractx.v13.Error())
		panic(_ra15e3049Return)
	}
}
