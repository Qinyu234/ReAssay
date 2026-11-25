package world

import "testing"

func TestCaptureAndCompare(t *testing.T) {
	__ractx := &_ra1a1e5192Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1a1e5192RecoverReturn(value)
	}()
	defer func() {
		_ra1a1e5192RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1a1e5192Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     *Snapshot
	v5     error
	v6     error
	v7     error
	v8     error
	v9     *Snapshot
	v10    Diff
	defers []func()
}

func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("a"))
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then5() {
	__ractx._ra1a1e5192Step6()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If2() {
	__ractx._ra1a1e5192IfInit4()
	if __ractx._ra1a1e5192Cond3() {
		__ractx._ra1a1e5192Then5()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192IfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("b.txt", []byte("b"))
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then10() {
	__ractx._ra1a1e5192Step11()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If7() {
	__ractx._ra1a1e5192IfInit9()
	if __ractx._ra1a1e5192Cond8() {
		__ractx._ra1a1e5192Then10()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then15() {
	__ractx._ra1a1e5192Step16()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If13() {
	if __ractx._ra1a1e5192Cond14() {
		__ractx._ra1a1e5192Then15()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond18() bool {
	return __ractx.v6 != nil
}
