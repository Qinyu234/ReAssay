package bash

import "reassay/world"

func (__ractx *_raa820e406Ctx) _raa820e406CaseBody13() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindMv, Src: __ractx.v0.Step.src, Dst: __ractx.v0.Step.dst}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case14() bool {
	return __ractx.t4 == stepRm
}
func (__ractx *_raa820e406Ctx) _raa820e406CaseBody15() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindRm, Path: __ractx.v0.Step.path}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case16() bool {
	return __ractx.t4 == stepMkdir
}
func (__ractx *_raa820e406Ctx) _raa820e406CaseBody17() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindMkdir, Path: __ractx.v0.Step.path}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case18() bool {
	return __ractx.t4 == stepRmdir
}
func (__ractx *_raa820e406Ctx) _raa820e406CaseBody19() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindRmdir, Path: __ractx.v0.Step.path}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case20() bool {
	return __ractx.t4 == stepSed
}
func (__ractx *_raa820e406Ctx) _raa820e406CaseBody21() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindSedSubst, Path: __ractx.v0.Step.path}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406SwitchEnd22() {
}
func (__ractx *_raa820e406Ctx) _raa820e406Case23() {
	if __ractx._raa820e406Case20() {
		__ractx._raa820e406CaseBody21()
		return
	} else {
		__ractx._raa820e406SwitchEnd22()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case24() {
	if __ractx._raa820e406Case18() {
		__ractx._raa820e406CaseBody19()
		return
	} else {
		__ractx._raa820e406Case23()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case25() {
	if __ractx._raa820e406Case16() {
		__ractx._raa820e406CaseBody17()
		return
	} else {
		__ractx._raa820e406Case24()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case26() {
	if __ractx._raa820e406Case14() {
		__ractx._raa820e406CaseBody15()
		return
	} else {
		__ractx._raa820e406Case25()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case27() {
	if __ractx._raa820e406Case12() {
		__ractx._raa820e406CaseBody13()
		return
	} else {
		__ractx._raa820e406Case26()
	}
}
