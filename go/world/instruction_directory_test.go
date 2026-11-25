package world

import "testing"

func TestRmdirRoundTrip(t *testing.T) {
	__ractx := &_ra706d6826Ctx{v0: t}
	defer func() {
		value := recover()
		_ra706d6826RecoverReturn(value)
	}()
	defer func() {
		_ra706d6826RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra706d6826Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     Op
	v5     error
	v6     error
	v7     bool
	v8     error
	v9     bool
	defers []func()
}

func (__ractx *_ra706d6826Ctx) _ra706d6826Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra706d6826Ctx) _ra706d6826IfInit4() {
	__ractx.v2 = __ractx.v1.CreateDir("d")
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Then5() {
	__ractx._ra706d6826Step6()
}
func (__ractx *_ra706d6826Ctx) _ra706d6826If2() {
	__ractx._ra706d6826IfInit4()
	if __ractx._ra706d6826Cond3() {
		__ractx._ra706d6826Then5()
	}
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step7() {
	__ractx.v3 = Op{Kind: KindRmdir, Path: "d"}
	__ractx.v4, __ractx.v5 = __ractx.v3.Inverse(__ractx.v1)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Then10() {
	__ractx._ra706d6826Step11()
}
func (__ractx *_ra706d6826Ctx) _ra706d6826If8() {
	if __ractx._ra706d6826Cond9() {
		__ractx._ra706d6826Then10()
	}
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra706d6826Ctx) _ra706d6826IfInit14() {
	__ractx.v6 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Then15() {
	__ractx._ra706d6826Step16()
}
func (__ractx *_ra706d6826Ctx) _ra706d6826If12() {
	__ractx._ra706d6826IfInit14()
	if __ractx._ra706d6826Cond13() {
		__ractx._ra706d6826Then15()
	}
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Cond18() bool {
	return __ractx.v7
}
