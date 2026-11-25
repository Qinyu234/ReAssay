package world

import "testing"

func TestChainKeepsCallAcrossReopen(t *testing.T) {
	__ractx := &_ra6d0ec60Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6d0ec60RecoverReturn(value)
	}()
	defer func() {
		_ra6d0ec60RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6d0ec60Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     error
	v6     *Chain
	v7     Record
	v8     bool
	v9     error
	defers []func()
}

func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then4() {
	__ractx._ra6d0ec60Step5()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If2() {
	if __ractx._ra6d0ec60Cond3() {
		__ractx._ra6d0ec60Then4()
	}
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step6() {
	__ractx.v4, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")})
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then9() {
	__ractx._ra6d0ec60Step10()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If7() {
	if __ractx._ra6d0ec60Cond8() {
		__ractx._ra6d0ec60Then9()
	}
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60IfInit13() {
	_, __ractx.v5 = __ractx.v2.AppendAtom("echo hi > a.txt", "call_1", "g1", 1, []Pair{__ractx.v4})
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step15() {
	__ractx.v0.Fatalf("append: %v", __ractx.v5)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then14() {
	__ractx._ra6d0ec60Step15()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If11() {
	__ractx._ra6d0ec60IfInit13()
	if __ractx._ra6d0ec60Cond12() {
		__ractx._ra6d0ec60Then14()
	}
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step16() {
	__ractx.v6, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond18() bool {
	return __ractx.v3 != nil
}
