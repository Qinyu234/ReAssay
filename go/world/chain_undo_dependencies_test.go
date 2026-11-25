package world

import "testing"

func TestUndoNHandlesInverseDependingOnEarlierInverse(t *testing.T) {
	__ractx := &_rae776401bCtx{v0: t}
	defer func() {
		value := recover()
		_rae776401bRecoverReturn(value)
	}()
	defer func() {
		_rae776401bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae776401bCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     error
	v6     error
	v7     bool
	v8     error
	defers []func()
}

func (__ractx *_rae776401bCtx) _rae776401bStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_rae776401bCtx) _rae776401bCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae776401bCtx) _rae776401bStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae776401bCtx) _rae776401bThen4() {
	__ractx._rae776401bStep5()
}
func (__ractx *_rae776401bCtx) _rae776401bIf2() {
	if __ractx._rae776401bCond3() {
		__ractx._rae776401bThen4()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bStep6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "p", "P\n", "g1")
	__ractx.v4, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRm, Path: "p"})
}
func (__ractx *_rae776401bCtx) _rae776401bCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae776401bCtx) _rae776401bStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae776401bCtx) _rae776401bThen9() {
	__ractx._rae776401bStep10()
}
func (__ractx *_rae776401bCtx) _rae776401bIf7() {
	if __ractx._rae776401bCond8() {
		__ractx._rae776401bThen9()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bCond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rae776401bCtx) _rae776401bIfInit13() {
	_, __ractx.v5 = __ractx.v2.AppendAtom("rm p", "", "g1", 2, []Pair{__ractx.v4})
}
func (__ractx *_rae776401bCtx) _rae776401bStep15() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rae776401bCtx) _rae776401bThen14() {
	__ractx._rae776401bStep15()
}
func (__ractx *_rae776401bCtx) _rae776401bIf11() {
	__ractx._rae776401bIfInit13()
	if __ractx._rae776401bCond12() {
		__ractx._rae776401bThen14()
	}
}
func (__ractx *_rae776401bCtx) _rae776401bCond17() bool {
	return !__ractx.v1.IsHidden("p")
}
func (__ractx *_rae776401bCtx) _rae776401bStep19() {
	__ractx.v0.Fatal("test setup failed: after rm, p should be in the hidden set")
}
