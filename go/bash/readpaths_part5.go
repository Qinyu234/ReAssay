package bash

func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody12() {
	__ractx._raa56a4751Step13()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case14() bool {
	return _raa56a4751Any(func() bool {
		return __ractx.t4 == stepHead
	}, func() bool {
		return __ractx.t4 == stepWc
	})
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step16() {
	__ractx.v0.file(__ractx.v1.path)
}
func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody15() {
	__ractx._raa56a4751Step16()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case17() bool {
	return __ractx.t4 == stepDiff
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step19() {
	__ractx.v0.file(__ractx.v1.src)
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step20() {
	__ractx.v0.file(__ractx.v1.dst)
}
func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody18() {
	__ractx._raa56a4751Step19()
	__ractx._raa56a4751Step20()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case21() bool {
	return __ractx.t4 == stepPwd
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step23() {
	__ractx.v0.dir("")
}
func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody22() {
	__ractx._raa56a4751Step23()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case24() bool {
	return __ractx.t4 == stepPipe
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Cond27() bool {
	return __ractx.v1.inner != nil
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step29() {
	__ractx.v0.step(__ractx.v1.inner)
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Then28() {
	__ractx._raa56a4751Step29()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751If26() {
	if __ractx._raa56a4751Cond27() {
		__ractx._raa56a4751Then28()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody25() {
	__ractx._raa56a4751If26()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751SwitchEnd30() {
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case31() {
	if __ractx._raa56a4751Case24() {
		__ractx._raa56a4751CaseBody25()
		return
	} else {
		__ractx._raa56a4751SwitchEnd30()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case32() {
	if __ractx._raa56a4751Case21() {
		__ractx._raa56a4751CaseBody22()
		return
	} else {
		__ractx._raa56a4751Case31()
	}
}
