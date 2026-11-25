package auth

import "fmt"

func (__ractx *_ra2519075aCtx) _ra2519075aIfInit16() {
	__ractx.v4 = pathsWithin(__ractx.v0.write, __ractx.v1.write, "write")
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen17() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf14() {
	__ractx._ra2519075aIfInit16()
	if __ractx._ra2519075aCond15() {
		__ractx._ra2519075aThen17()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond19() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2519075aCtx) _ra2519075aIfInit20() {
	__ractx.v5 = execWithin(__ractx.v0.exec, __ractx.v1.exec)
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen21() {
	{
		__ractx.t2 = __ractx.v5
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf18() {
	__ractx._ra2519075aIfInit20()
	if __ractx._ra2519075aCond19() {
		__ractx._ra2519075aThen21()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond23() bool {
	return __ractx.v0.net && !__ractx.v1.net
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen24() {
	{
		__ractx.t2 = fmt.Errorf("permission escalation: network egress cannot go from disabled to enabled")
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf22() {
	if __ractx._ra2519075aCond23() {
		__ractx._ra2519075aThen24()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond26() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2519075aCtx) _ra2519075aIfInit27() {
	__ractx.v6 = checkBudgetWithin("write budget", __ractx.v0.maxBytes, __ractx.v1.maxBytes)
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen28() {
	{
		__ractx.t2 = __ractx.v6
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf25() {
	__ractx._ra2519075aIfInit27()
	if __ractx._ra2519075aCond26() {
		__ractx._ra2519075aThen28()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond30() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2519075aCtx) _ra2519075aIfInit31() {
	__ractx.v7 = checkBudgetWithin("atom limit", int64(__ractx.v0.maxAtoms), int64(__ractx.v1.maxAtoms))
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen32() {
	{
		__ractx.t2 = __ractx.v7
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf29() {
	__ractx._ra2519075aIfInit31()
	if __ractx._ra2519075aCond30() {
		__ractx._ra2519075aThen32()
	}
}
