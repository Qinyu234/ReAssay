package world

import "testing"

func TestHead(t *testing.T) {
	__ractx := &_ra1d1aaad1Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1d1aaad1RecoverReturn(value)
	}()
	defer func() {
		_ra1d1aaad1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1d1aaad1Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     int64
	v5     error
	v6     int64
	v7     error
	defers []func()
}

func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Then4() {
	__ractx._ra1d1aaad1Step5()
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1If2() {
	if __ractx._ra1d1aaad1Cond3() {
		__ractx._ra1d1aaad1Then4()
	}
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Cond7() bool {
	return __ractx.v5 != nil || __ractx.v4 != 0
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1IfInit8() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Head()
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Step10() {
	__ractx.v0.Fatalf("empty chain Head = %d, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Then9() {
	__ractx._ra1d1aaad1Step10()
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1If6() {
	__ractx._ra1d1aaad1IfInit8()
	if __ractx._ra1d1aaad1Cond7() {
		__ractx._ra1d1aaad1Then9()
	}
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Step11() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "b.txt", "b", "g1")
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Cond13() bool {
	return __ractx.v7 != nil || __ractx.v6 != 2
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1IfInit14() {
	__ractx.v6, __ractx.v7 = __ractx.v2.Head()
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Step16() {
	__ractx.v0.Fatalf("Head = %d, %v", __ractx.v6, __ractx.v7)
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1Then15() {
	__ractx._ra1d1aaad1Step16()
}
func (__ractx *_ra1d1aaad1Ctx) _ra1d1aaad1If12() {
	__ractx._ra1d1aaad1IfInit14()
	if __ractx._ra1d1aaad1Cond13() {
		__ractx._ra1d1aaad1Then15()
	}
}
