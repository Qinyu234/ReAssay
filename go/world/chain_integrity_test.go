package world

import "testing"

func TestVerifyAcceptsThreeAppends(t *testing.T) {
	__ractx := &_ra5f9d8d34Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5f9d8d34RecoverReturn(value)
	}()
	defer func() {
		_ra5f9d8d34RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5f9d8d34Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     []Record
	v6     int
	v7     Record
	v8     string
	v9     bool
	v10    int64
	v11    error
	defers []func()
	t13    []Record
}

func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then4() {
	__ractx._ra5f9d8d34Step5()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If2() {
	if __ractx._ra5f9d8d34Cond3() {
		__ractx._ra5f9d8d34Then4()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "b.txt", "b", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "c.txt", "c", "g2")
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34IfInit9() {
	__ractx.v4 = __ractx.v2.Verify()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step11() {
	__ractx.v0.Fatalf("verify: %v", __ractx.v4)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then10() {
	__ractx._ra5f9d8d34Step11()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If7() {
	__ractx._ra5f9d8d34IfInit9()
	if __ractx._ra5f9d8d34Cond8() {
		__ractx._ra5f9d8d34Then10()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step12() {
	__ractx.v5, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then15() {
	__ractx._ra5f9d8d34Step16()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If13() {
	if __ractx._ra5f9d8d34Cond14() {
		__ractx._ra5f9d8d34Then15()
	}
}
