package main

import "testing"

func _rae742950bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae742950bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestValidMountName(t *testing.T) {
	__ractx := &_ra7d92682bCtx{v0: t}
	defer func() {
		value := recover()
		_ra7d92682bRecoverReturn(value)
	}()
	defer func() {
		_ra7d92682bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7d92682bCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	defers []func()
	t4     []string
	t5     []string
}

func (__ractx *_ra7d92682bCtx) _ra7d92682bRangeValue2() {
	__ractx.t4 = []string{"alice", "Alice-1", "a_b", "0"}
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bCond5() bool {
	return !validMountName(__ractx.v1)
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bStep7() {
	__ractx.v0.Errorf("%q should be valid", __ractx.v1)
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bThen6() {
	__ractx._ra7d92682bStep7()
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bIf4() {
	if __ractx._ra7d92682bCond5() {
		__ractx._ra7d92682bThen6()
	}
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bLoop3() {
	__ractx._ra7d92682bIf4()
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bRange1() {
	__ractx._ra7d92682bRangeValue2()
	for _, __ractx.v1 = range __ractx.t4 {
		if _ra7d92682bRunLoop(1, func() {
			__ractx._ra7d92682bLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bRangeValue9() {
	__ractx.t5 = []string{"", ".", "..", "a/b", `a\b`, "a b", "café", "a.b"}
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bCond12() bool {
	return validMountName(__ractx.v2)
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bStep14() {
	__ractx.v0.Errorf("%q should be invalid", __ractx.v2)
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bThen13() {
	__ractx._ra7d92682bStep14()
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bIf11() {
	if __ractx._ra7d92682bCond12() {
		__ractx._ra7d92682bThen13()
	}
}
func (__ractx *_ra7d92682bCtx) _ra7d92682bLoop10() {
	__ractx._ra7d92682bIf11()
}
