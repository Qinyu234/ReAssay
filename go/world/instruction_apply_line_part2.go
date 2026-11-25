package world

import "fmt"

func (__ractx *_ra2542259cCtx) _ra2542259cThen20() {
	{
		__ractx.t2 = __ractx.v7
		panic(_ra2542259cReturn)
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cIf18() {
	if __ractx._ra2542259cCond19() {
		__ractx._ra2542259cThen20()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep21() {
	__ractx.v8, __ractx.v9 = __ractx.v6.Splice(__ractx.v0.From, __ractx.v0.To, nil)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCond23() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra2542259cCtx) _ra2542259cThen24() {
	{
		__ractx.t2 = __ractx.v9
		panic(_ra2542259cReturn)
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cIf22() {
	if __ractx._ra2542259cCond23() {
		__ractx._ra2542259cThen24()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep25() {
	__ractx.v5 = __ractx.v8.Render()
}
func (__ractx *_ra2542259cCtx) _ra2542259cCaseBody16() {
	__ractx._ra2542259cStep17()
	__ractx._ra2542259cIf18()
	__ractx._ra2542259cStep21()
	__ractx._ra2542259cIf22()
	__ractx._ra2542259cStep25()
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase26() bool {
	return __ractx.t11 == KindSedRestore
}
func (__ractx *_ra2542259cCtx) _ra2542259cStep28() {
	__ractx.v5, __ractx.v4 = RestoreBytes(__ractx.v3, __ractx.v0.Pre, __ractx.v0.Post, __ractx.v0.Anchor, __ractx.v0.Hint)
}
func (__ractx *_ra2542259cCtx) _ra2542259cCaseBody27() {
	__ractx._ra2542259cStep28()
}
func (__ractx *_ra2542259cCtx) _ra2542259cSwitchDefault29() {
	{
		__ractx.t2 = fmt.Errorf("unregistered command kind: %s", __ractx.v0.Kind)
		panic(_ra2542259cReturn)
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase30() {
	if __ractx._ra2542259cCase26() {
		__ractx._ra2542259cCaseBody27()
		return
	} else {
		__ractx._ra2542259cSwitchDefault29()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase31() {
	if __ractx._ra2542259cCase15() {
		__ractx._ra2542259cCaseBody16()
		return
	} else {
		__ractx._ra2542259cCase30()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase32() {
	if __ractx._ra2542259cCase12() {
		__ractx._ra2542259cCaseBody13()
		return
	} else {
		__ractx._ra2542259cCase31()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cCase33() {
	if __ractx._ra2542259cCase9() {
		__ractx._ra2542259cCaseBody10()
		return
	} else {
		__ractx._ra2542259cCase32()
	}
}
