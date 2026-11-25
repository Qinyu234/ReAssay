package auth

import "testing"

func checkExportedNames(t *testing.T, found map[string]bool) {
	__ractx := &_ra3beddf3bCtx{v0: t, v1: found}
	defer func() {
		value := recover()
		_ra3beddf3bRecoverReturn(value)
	}()
	defer func() {
		_ra3beddf3bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3beddf3bCtx struct {
	v0     *testing.T
	v1     map[string]bool
	v2     map[string]bool
	v3     string
	v4     string
	defers []func()
	t6     map[string]bool
	t7     map[string]bool
}

func (__ractx *_ra3beddf3bCtx) _ra3beddf3bStep1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bStep2() {
	__ractx.v2 = map[string]bool{"type Rights": true,
		"type Options": true, "func Attenuate": true, "func Grant": true,
		"method Rights.Within": true, "method Rights.AllowsRead": true,
		"method Rights.AllowsWrite": true, "method Rights.AllowsExec": true,
		"method Rights.MaxBytes": true, "method Rights.MaxAtoms": true}
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bRangeValue4() {
	__ractx.t6 = __ractx.v1
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bCond7() bool {
	return !__ractx.v2[__ractx.v3]
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bStep9() {
	__ractx.v0.Errorf("exported API outside the spec: %s", __ractx.v3)
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bThen8() {
	__ractx._ra3beddf3bStep9()
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bIf6() {
	if __ractx._ra3beddf3bCond7() {
		__ractx._ra3beddf3bThen8()
	}
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bLoop5() {
	__ractx._ra3beddf3bIf6()
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bRange3() {
	__ractx._ra3beddf3bRangeValue4()
	for __ractx.v3 = range __ractx.t6 {
		if _ra3beddf3bRunLoop(1, func() {
			__ractx._ra3beddf3bLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bRangeValue11() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bCond14() bool {
	return !__ractx.v1[__ractx.v4]
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bStep16() {
	__ractx.v0.Errorf("missing exported API: %s", __ractx.v4)
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bThen15() {
	__ractx._ra3beddf3bStep16()
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bIf13() {
	if __ractx._ra3beddf3bCond14() {
		__ractx._ra3beddf3bThen15()
	}
}
func (__ractx *_ra3beddf3bCtx) _ra3beddf3bLoop12() {
	__ractx._ra3beddf3bIf13()
}
