package world

import "testing"

func TestVerifyRejectsEditedCall(t *testing.T) {
	__ractx := &_raa0498d26Ctx{v0: t}
	defer func() {
		value := recover()
		_raa0498d26RecoverReturn(value)
	}()
	defer func() {
		_raa0498d26RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa0498d26Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Pair
	v5     error
	v6     []string
	v7     string
	v8     error
	defers []func()
}

func (__ractx *_raa0498d26Ctx) _raa0498d26Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Then4() {
	__ractx._raa0498d26Step5()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26If2() {
	if __ractx._raa0498d26Cond3() {
		__ractx._raa0498d26Then4()
	}
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step6() {
	__ractx.v4, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")})
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Then9() {
	__ractx._raa0498d26Step10()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26If7() {
	if __ractx._raa0498d26Cond8() {
		__ractx._raa0498d26Then9()
	}
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa0498d26Ctx) _raa0498d26IfInit13() {
	_, __ractx.v5 = __ractx.v2.AppendAtom("echo hi > a.txt", "call_1", "g1", 1, []Pair{__ractx.v4})
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step15() {
	__ractx.v0.Fatalf("append: %v", __ractx.v5)
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Then14() {
	__ractx._raa0498d26Step15()
}
func (__ractx *_raa0498d26Ctx) _raa0498d26If11() {
	__ractx._raa0498d26IfInit13()
	if __ractx._raa0498d26Cond12() {
		__ractx._raa0498d26Then14()
	}
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Step16() {
	__ractx.v6 = chainRawLines(__ractx.v0, __ractx.v2)
}
func (__ractx *_raa0498d26Ctx) _raa0498d26Cond18() bool {
	return len(__ractx.v6) != 1
}
