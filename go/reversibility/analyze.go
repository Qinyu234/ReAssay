package reversibility

import "reassay/world"

func Analyze(ops []world.Op) (result1 Plan) {
	__ractx := &_ra4b6aa3ffCtx{v0: ops}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra4b6aa3ffRecoverReturn(value)
	}()
	defer func() {
		_ra4b6aa3ffRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4b6aa3ffCtx struct {
	v0     []world.Op
	t1     Plan
	v2     Plan
	v3     []string
	v4     world.Op
	v5     Class
	v6     string
	defers []func()
	t8     []world.Op
	t9     Class
}

func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep1() {
	__ractx.v2 = Plan{Class: Reversible}
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffRangeValue3() {
	__ractx.t8 = __ractx.v0
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep5() {
	__ractx.v5, __ractx.v6 = classOf(__ractx.v4.Kind)
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCond7() bool {
	return __ractx.v5 > __ractx.v2.Class
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep9() {
	__ractx.v2.Class = __ractx.v5
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffThen8() {
	__ractx._ra4b6aa3ffStep9()
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffIf6() {
	if __ractx._ra4b6aa3ffCond7() {
		__ractx._ra4b6aa3ffThen8()
	}
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCase11() bool {
	return __ractx.t9 == Irreversible
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep13() {
	__ractx.v2.NeedsCheckpoint = true
	__ractx.v2.Residuals = append(__ractx.v2.Residuals, irreversibleResidual(__ractx.v4))
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCaseBody12() {
	__ractx._ra4b6aa3ffStep13()
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCase14() bool {
	return __ractx.t9 == Conditional
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep16() {
	__ractx.v2.NeedsCheckpoint = true
	__ractx.v2.Residuals = append(__ractx.v2.Residuals, conditionalResidual(__ractx.v4))
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCaseBody15() {
	__ractx._ra4b6aa3ffStep16()
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffSwitchEnd17() {
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCase18() {
	if __ractx._ra4b6aa3ffCase14() {
		__ractx._ra4b6aa3ffCaseBody15()
		return
	} else {
		__ractx._ra4b6aa3ffSwitchEnd17()
	}
}
