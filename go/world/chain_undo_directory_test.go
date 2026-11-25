package world

import "testing"

func TestUndoNHandlesInverseDependingOnEarlierDirectoryInverse(t *testing.T) {
	__ractx := &_ra3b36174eCtx{v0: t}
	defer func() {
		value := recover()
		_ra3b36174eRecoverReturn(value)
	}()
	defer func() {
		_ra3b36174eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3b36174eCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     error
	v6     Pair
	v7     error
	v8     error
	v9     bool
	v10    error
	defers []func()
}

func (__ractx *_ra3b36174eCtx) _ra3b36174eStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen4() {
	__ractx._ra3b36174eStep5()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf2() {
	if __ractx._ra3b36174eCond3() {
		__ractx._ra3b36174eThen4()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep6() {
	__ractx.v4, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindMkdir, Path: "d"})
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen9() {
	__ractx._ra3b36174eStep10()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf7() {
	if __ractx._ra3b36174eCond8() {
		__ractx._ra3b36174eThen9()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIfInit13() {
	_, __ractx.v5 = __ractx.v2.AppendAtom("mkdir d", "", "g1", 1, []Pair{__ractx.v4})
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep15() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen14() {
	__ractx._ra3b36174eStep15()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf11() {
	__ractx._ra3b36174eIfInit13()
	if __ractx._ra3b36174eCond12() {
		__ractx._ra3b36174eThen14()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep16() {
	__ractx.v6, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRmdir, Path: "d"})
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond18() bool {
	return __ractx.v3 != nil
}
