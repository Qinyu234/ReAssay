package world

import "testing"

func TestUndoRefusesAtEffect(t *testing.T) {
	__ractx := &_ra2079c68Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2079c68RecoverReturn(value)
	}()
	defer func() {
		_ra2079c68RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2079c68Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     error
	v6     error
	v7     bool
	v8     Pair
	v9     error
	v10    int64
	v11    int64
	v12    bool
	defers []func()
}

func (__ractx *_ra2079c68Ctx) _ra2079c68Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then4() {
	__ractx._ra2079c68Step5()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If2() {
	if __ractx._ra2079c68Cond3() {
		__ractx._ra2079c68Then4()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step6() {
	__ractx.v4, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("after\n")})
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then9() {
	__ractx._ra2079c68Step10()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If7() {
	if __ractx._ra2079c68Cond8() {
		__ractx._ra2079c68Then9()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68IfInit13() {
	_, __ractx.v5 = __ractx.v2.Append("write a.txt", []Pair{__ractx.v4})
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step15() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then14() {
	__ractx._ra2079c68Step15()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If11() {
	__ractx._ra2079c68IfInit13()
	if __ractx._ra2079c68Cond12() {
		__ractx._ra2079c68Then14()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond17() bool {
	return __ractx.v6 != nil
}
