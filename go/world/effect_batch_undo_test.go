package world

import "testing"

func TestUndoBatchRollsBackBeforeEffect(t *testing.T) {
	__ractx := &_ra4e8c64c7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra4e8c64c7RecoverReturn(value)
	}()
	defer func() {
		_ra4e8c64c7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4e8c64c7Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     error
	v6     Pair
	v7     error
	v8     string
	v9     error
	v10    string
	v11    int64
	v12    error
	defers []func()
}

func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then4() {
	__ractx._ra4e8c64c7Step5()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If2() {
	if __ractx._ra4e8c64c7Cond3() {
		__ractx._ra4e8c64c7Then4()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step6() {
	__ractx.v4, __ractx.v3 = EffectPair(Effect{Tier: 1,
		Resource: "git", Identity: "head-old", Before: "head-old",
		After: "head-new", Compensation: "git -C . reset --hard head-old"})
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then9() {
	__ractx._ra4e8c64c7Step10()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If7() {
	if __ractx._ra4e8c64c7Cond8() {
		__ractx._ra4e8c64c7Then9()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7IfInit13() {
	_, __ractx.v5 = __ractx.v2.Append("git commit -m two", []Pair{__ractx.v4})
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step15() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then14() {
	__ractx._ra4e8c64c7Step15()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If11() {
	__ractx._ra4e8c64c7IfInit13()
	if __ractx._ra4e8c64c7Cond12() {
		__ractx._ra4e8c64c7Then14()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step16() {
	__ractx.v6, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("after\n")})
}
