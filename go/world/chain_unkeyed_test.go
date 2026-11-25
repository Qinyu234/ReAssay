package world

import (
	"strings"
	"testing"
)

func TestUnkeyedChainCanBeRecomputedByAttacker(t *testing.T) {
	__ractx := &_ra45b1a80dCtx{v0: t}
	defer func() {
		value := recover()
		_ra45b1a80dRecoverReturn(value)
	}()
	defer func() {
		_ra45b1a80dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra45b1a80dCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     string
	v5     []Record
	v6     string
	v7     int
	v8     string
	v9     error
	v10    error
	defers []func()
	t12    []string
	t13    []Record
}

func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dThen4() {
	__ractx._ra45b1a80dStep5()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dIf2() {
	if __ractx._ra45b1a80dCond3() {
		__ractx._ra45b1a80dThen4()
	}
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dRangeValue7() {
	__ractx.t12 = []string{"a.txt", "b.txt", "c.txt"}
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep9() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v4, strings.TrimSuffix(__ractx.v4, ".txt"), "g1")
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dLoop8() {
	__ractx._ra45b1a80dStep9()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dRange6() {
	__ractx._ra45b1a80dRangeValue7()
	for _, __ractx.v4 = range __ractx.t12 {
		if _ra45b1a80dRunLoop(1, func() {
			__ractx._ra45b1a80dLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep10() {
	__ractx.v5, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dCond12() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep14() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dThen13() {
	__ractx._ra45b1a80dStep14()
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dIf11() {
	if __ractx._ra45b1a80dCond12() {
		__ractx._ra45b1a80dThen13()
	}
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dStep15() {
	__ractx.v5[1].Pairs[0].Inverse.Path = "somewhere-else.txt"
	__ractx.v6 = ""
}
func (__ractx *_ra45b1a80dCtx) _ra45b1a80dRangeValue17() {
	__ractx.t13 = __ractx.v5
}
