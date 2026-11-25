package world

import "testing"

func roundTrip(t *testing.T, op Op, setup map[string]string) {
	__ractx := &_ra74d0fe9Ctx{v0: t, v1: op, v2: setup}
	defer func() {
		value := recover()
		_ra74d0fe9RecoverReturn(value)
	}()
	defer func() {
		_ra74d0fe9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra74d0fe9Ctx struct {
	v0     *testing.T
	v1     Op
	v2     map[string]string
	v3     *World
	v4     string
	v5     string
	v6     error
	v7     map[string][]byte
	v8     error
	v9     Op
	v10    error
	v11    error
	v12    map[string][]byte
	defers []func()
	t14    map[string]string
}

func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step1() {
	__ractx.v0.Helper()
	__ractx.v3 = tempWorld(__ractx.v0)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9RangeValue3() {
	__ractx.t14 = __ractx.v2
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9IfInit7() {
	__ractx.v6 = __ractx.v3.WriteBytes(__ractx.v4, []byte(__ractx.v5))
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step9() {
	__ractx.v0.Fatalf("setup %s: %v", __ractx.v4, __ractx.v6)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then8() {
	__ractx._ra74d0fe9Step9()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If5() {
	__ractx._ra74d0fe9IfInit7()
	if __ractx._ra74d0fe9Cond6() {
		__ractx._ra74d0fe9Then8()
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Loop4() {
	__ractx._ra74d0fe9If5()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Range2() {
	__ractx._ra74d0fe9RangeValue3()
	for __ractx.v4, __ractx.v5 = range __ractx.t14 {
		if _ra74d0fe9RunLoop(1, func() {
			__ractx._ra74d0fe9Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step10() {
	__ractx.v7, __ractx.v8 = __ractx.v3.snapshot()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond12() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step14() {
	__ractx.v0.Fatalf("snapshot: %v", __ractx.v8)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then13() {
	__ractx._ra74d0fe9Step14()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If11() {
	if __ractx._ra74d0fe9Cond12() {
		__ractx._ra74d0fe9Then13()
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step15() {
	__ractx.v9, __ractx.v8 = __ractx.v1.Inverse(__ractx.v3)
}
