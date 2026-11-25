package world

import (
	"errors"
	"testing"
)

func TestReservedDeviceNameBoundaries(t *testing.T) {
	__ractx := &_ra212fe180Ctx{v0: t}
	defer func() {
		value := recover()
		_ra212fe180RecoverReturn(value)
	}()
	defer func() {
		_ra212fe180RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra212fe180Ctx struct {
	v0 *testing.T
	v1 struct {
		name     string
		reserved bool
	}
	v2     *World
	v3     string
	v4     error
	v5     string
	v6     error
	defers []func()
	t8     []struct {
		name     string
		reserved bool
	}
	t9  []string
	t10 []string
}

func (__ractx *_ra212fe180Ctx) _ra212fe180RangeValue2() {
	__ractx.t8 = reservedNameCases
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Step4() {
	__ractx.v0.Run(__ractx.v1.name, func(t *testing.T) {
		if got := reservedName(__ractx.v1.name); got != __ractx.v1.reserved {
			t.Fatalf("reservedName(%q) = %v, want %v", __ractx.v1.name, got, __ractx.v1.reserved)
		}
		if got := validSegment(__ractx.v1.name); got == __ractx.v1.reserved {
			t.Fatalf("validSegment(%q) = %v, conflicts with reservedName=%v", __ractx.v1.name, got, __ractx.v1.reserved)
		}
	})
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Loop3() {
	__ractx._ra212fe180Step4()
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Range1() {
	__ractx._ra212fe180RangeValue2()
	for _, __ractx.v1 = range __ractx.t8 {
		if _ra212fe180RunLoop(1, func() {
			__ractx._ra212fe180Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Step5() {
	__ractx.v2 = tempWorld(__ractx.v0)
}
func (__ractx *_ra212fe180Ctx) _ra212fe180RangeValue7() {
	__ractx.t9 = []string{"COM1", "lpt9.txt", "CON.txt"}
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Cond10() bool {
	return !errors.Is(__ractx.v4, ErrInvalidPath)
}
func (__ractx *_ra212fe180Ctx) _ra212fe180IfInit11() {
	__ractx.v4 = __ractx.v2.WriteBytes(__ractx.v3, []byte("pwn"))
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Step13() {
	__ractx.v0.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", __ractx.v3, __ractx.v4)
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Then12() {
	__ractx._ra212fe180Step13()
}
func (__ractx *_ra212fe180Ctx) _ra212fe180If9() {
	__ractx._ra212fe180IfInit11()
	if __ractx._ra212fe180Cond10() {
		__ractx._ra212fe180Then12()
	}
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Loop8() {
	__ractx._ra212fe180If9()
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Range6() {
	__ractx._ra212fe180RangeValue7()
	for _, __ractx.v3 = range __ractx.t9 {
		if _ra212fe180RunLoop(2, func() {
			__ractx._ra212fe180Loop8()
		}) {
			return
		}
	}
}
