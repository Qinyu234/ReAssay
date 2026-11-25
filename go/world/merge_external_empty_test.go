package world

import "testing"

func TestMergeExternalEmptiedFileFallsBackToRedirect(t *testing.T) {
	__ractx := &_ra87e571c7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra87e571c7RecoverReturn(value)
	}()
	defer func() {
		_ra87e571c7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra87e571c7Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     *Snapshot
	v4     error
	v5     error
	v6     *Snapshot
	v7     []Pair
	v8     error
	v9     []byte
	defers []func()
}

func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p.txt", []byte("abc"))
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then5() {
	__ractx._ra87e571c7Step6()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If2() {
	__ractx._ra87e571c7IfInit4()
	if __ractx._ra87e571c7Cond3() {
		__ractx._ra87e571c7Then5()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Capture()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then10() {
	__ractx._ra87e571c7Step11()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If8() {
	if __ractx._ra87e571c7Cond9() {
		__ractx._ra87e571c7Then10()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7IfInit14() {
	__ractx.v5 = __ractx.v1.WriteBytes("p.txt", nil)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then15() {
	__ractx._ra87e571c7Step16()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If12() {
	__ractx._ra87e571c7IfInit14()
	if __ractx._ra87e571c7Cond13() {
		__ractx._ra87e571c7Then15()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step17() {
	__ractx.v6, __ractx.v4 = __ractx.v1.Capture()
}
