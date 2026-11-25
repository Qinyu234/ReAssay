package world

import (
	"errors"
	"testing"
)

func TestHideUnhideRoundTrip(t *testing.T) {
	__ractx := &_ra9219022fCtx{v0: t}
	defer func() {
		value := recover()
		_ra9219022fRecoverReturn(value)
	}()
	defer func() {
		_ra9219022fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9219022fCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     bool
	v6     error
	v7     []byte
	v8     error
	defers []func()
}

func (__ractx *_ra9219022fCtx) _ra9219022fStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra9219022fCtx) _ra9219022fIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.bin", []byte{0, 1, 255})
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen5() {
	__ractx._ra9219022fStep6()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf2() {
	__ractx._ra9219022fIfInit4()
	if __ractx._ra9219022fCond3() {
		__ractx._ra9219022fThen5()
	}
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9219022fCtx) _ra9219022fIfInit9() {
	__ractx.v3 = __ractx.v1.Hide("a.bin")
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep11() {
	__ractx.v0.Fatalf("hide: %v", __ractx.v3)
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen10() {
	__ractx._ra9219022fStep11()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf7() {
	__ractx._ra9219022fIfInit9()
	if __ractx._ra9219022fCond8() {
		__ractx._ra9219022fThen10()
	}
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond13() bool {
	return !errors.Is(__ractx.v4, ErrNotVisible)
}
func (__ractx *_ra9219022fCtx) _ra9219022fIfInit14() {
	_, __ractx.v4 = __ractx.v1.ReadBytes("a.bin")
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep16() {
	__ractx.v0.Fatalf("read after hide = %v, want ErrNotVisible", __ractx.v4)
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen15() {
	__ractx._ra9219022fStep16()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf12() {
	__ractx._ra9219022fIfInit14()
	if __ractx._ra9219022fCond13() {
		__ractx._ra9219022fThen15()
	}
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond18() bool {
	return __ractx.v5
}
func (__ractx *_ra9219022fCtx) _ra9219022fIfInit19() {
	__ractx.v5, _ = __ractx.v1.ExistsFile("a.bin")
}
