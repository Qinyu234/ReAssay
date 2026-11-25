package world

import "testing"

func assertMergePairRoundTrip(t *testing.T, w *World, pair Pair, prior, content []byte) {
	__ractx := &_ra40ddfd99Ctx{v0: t, v1: w, v2: pair, v3: prior, v4: content}
	defer func() {
		value := recover()
		_ra40ddfd99RecoverReturn(value)
	}()
	defer func() {
		_ra40ddfd99RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra40ddfd99Ctx struct {
	v0     *testing.T
	v1     *World
	v2     Pair
	v3     []byte
	v4     []byte
	v5     error
	v6     error
	v7     []byte
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99IfInit4() {
	__ractx.v5 = __ractx.v1.WriteBytes("p", __ractx.v3)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step6() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then5() {
	__ractx._ra40ddfd99Step6()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If2() {
	__ractx._ra40ddfd99IfInit4()
	if __ractx._ra40ddfd99Cond3() {
		__ractx._ra40ddfd99Then5()
	}
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond8() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99IfInit9() {
	__ractx.v6 = __ractx.v2.Forward.Apply(__ractx.v1)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step11() {
	__ractx.v0.Fatalf("forward: %v", __ractx.v6)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then10() {
	__ractx._ra40ddfd99Step11()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If7() {
	__ractx._ra40ddfd99IfInit9()
	if __ractx._ra40ddfd99Cond8() {
		__ractx._ra40ddfd99Then10()
	}
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step12() {
	__ractx.v7, __ractx.v8 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond14() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step16() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then15() {
	__ractx._ra40ddfd99Step16()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If13() {
	if __ractx._ra40ddfd99Cond14() {
		__ractx._ra40ddfd99Then15()
	}
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond18() bool {
	return string(__ractx.v7) != string(__ractx.v4)
}
