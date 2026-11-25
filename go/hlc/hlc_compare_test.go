package hlc

import "testing"

func TestCompareTotalOrder(t *testing.T) {
	__ractx := &_racd4ee3e4Ctx{v0: t}
	defer func() {
		value := recover()
		_racd4ee3e4RecoverReturn(value)
	}()
	defer func() {
		_racd4ee3e4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racd4ee3e4Ctx struct {
	v0     *testing.T
	v1     []Stamp
	v2     int
	v3     int
	v4     Stamp
	v5     Stamp
	v6     int
	v7     int
	v8     int
	v9     int
	v10    int
	v11    Stamp
	v12    Stamp
	v13    Stamp
	v14    Stamp
	v15    Stamp
	v16    []Stamp
	v17    int
	defers []func()
	t19    []Stamp
	t20    []Stamp
	t21    []Stamp
	t22    []Stamp
	t23    []Stamp
}

func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step1() {
	__ractx.v1 = []Stamp{{Wall: 0, Counter: 0, Node: ""}, {Wall: 0,
		Counter: 0, Node: "a"}, {Wall: 0, Counter: 0, Node: "b"},
		{Wall: 0, Counter: 1, Node: "a"}, {Wall: 1, Counter: 0,
			Node: "a"}, {Wall: 1, Counter: 0, Node: "b"}, {Wall: 1,
			Counter: 7, Node: "a"}, {Wall: 9, Counter: 0, Node: "a"}, {Wall: -1, Counter: 99, Node: "z"}}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4RangeValue3() {
	__ractx.t19 = __ractx.v1
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4RangeValue6() {
	__ractx.t20 = __ractx.v1
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step8() {
	__ractx.v4, __ractx.v5 = __ractx.v1[__ractx.v2], __ractx.v1[__ractx.v3]
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond10() bool {
	return __ractx.v6 != __ractx.v7
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4IfInit11() {
	__ractx.v6, __ractx.v7 = Compare(__ractx.v4, __ractx.v5), -Compare(__ractx.v5, __ractx.v4)
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step13() {
	__ractx.v0.Fatalf("antisymmetry failed: Compare(%v,%v)=%d, -Compare(%v,%v)=%d",
		__ractx.v4, __ractx.v5, __ractx.v6, __ractx.v5, __ractx.v4, __ractx.v7)
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Then12() {
	__ractx._racd4ee3e4Step13()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4If9() {
	__ractx._racd4ee3e4IfInit11()
	if __ractx._racd4ee3e4Cond10() {
		__ractx._racd4ee3e4Then12()
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond15() bool {
	return __ractx.v2 == __ractx.v3 && Compare(__ractx.v4, __ractx.v5) != 0
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step17() {
	__ractx.v0.Fatalf("Compare(%v,%v) should be 0, actual %d", __ractx.v4, __ractx.v5, Compare(__ractx.v4, __ractx.v5))
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Then16() {
	__ractx._racd4ee3e4Step17()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4If14() {
	if __ractx._racd4ee3e4Cond15() {
		__ractx._racd4ee3e4Then16()
	}
}
