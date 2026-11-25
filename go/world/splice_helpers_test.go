package world

import "testing"

func spliceRoundTrip(t *testing.T, prior []byte, op Op) {
	__ractx := &_rad78c5dd7Ctx{v0: t, v1: prior, v2: op}
	defer func() {
		value := recover()
		_rad78c5dd7RecoverReturn(value)
	}()
	defer func() {
		_rad78c5dd7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad78c5dd7Ctx struct {
	v0     *testing.T
	v1     []byte
	v2     Op
	v3     *World
	v4     error
	v5     Op
	v6     error
	v7     error
	v8     error
	v9     []byte
	defers []func()
}

func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step1() {
	__ractx.v0.Helper()
	__ractx.v3 = tempWorld(__ractx.v0)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7IfInit4() {
	__ractx.v4 = __ractx.v3.WriteBytes("p", __ractx.v1)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Then5() {
	__ractx._rad78c5dd7Step6()
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7If2() {
	__ractx._rad78c5dd7IfInit4()
	if __ractx._rad78c5dd7Cond3() {
		__ractx._rad78c5dd7Then5()
	}
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step7() {
	__ractx.v5, __ractx.v6 = __ractx.v2.Inverse(__ractx.v3)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step11() {
	__ractx.v0.Fatalf("inverse: %v", __ractx.v6)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Then10() {
	__ractx._rad78c5dd7Step11()
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7If8() {
	if __ractx._rad78c5dd7Cond9() {
		__ractx._rad78c5dd7Then10()
	}
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Cond13() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7IfInit14() {
	__ractx.v7 = __ractx.v2.Apply(__ractx.v3)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Step16() {
	__ractx.v0.Fatalf("apply: %v", __ractx.v7)
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Then15() {
	__ractx._rad78c5dd7Step16()
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7If12() {
	__ractx._rad78c5dd7IfInit14()
	if __ractx._rad78c5dd7Cond13() {
		__ractx._rad78c5dd7Then15()
	}
}
func (__ractx *_rad78c5dd7Ctx) _rad78c5dd7Cond18() bool {
	return __ractx.v8 != nil
}
