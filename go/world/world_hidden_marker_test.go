package world

import "testing"

func TestWriteClearsHiddenMarker(t *testing.T) {
	__ractx := &_ra5c6ebb38Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5c6ebb38RecoverReturn(value)
	}()
	defer func() {
		_ra5c6ebb38RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5c6ebb38Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     string
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("old"))
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then5() {
	__ractx._ra5c6ebb38Step6()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If2() {
	__ractx._ra5c6ebb38IfInit4()
	if __ractx._ra5c6ebb38Cond3() {
		__ractx._ra5c6ebb38Then5()
	}
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38IfInit9() {
	__ractx.v3 = __ractx.v1.Hide("a.txt")
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then10() {
	__ractx._ra5c6ebb38Step11()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If7() {
	__ractx._ra5c6ebb38IfInit9()
	if __ractx._ra5c6ebb38Cond8() {
		__ractx._ra5c6ebb38Then10()
	}
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38IfInit14() {
	__ractx.v4 = __ractx.v1.WriteBytes("a.txt", []byte("new"))
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step16() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then15() {
	__ractx._ra5c6ebb38Step16()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If12() {
	__ractx._ra5c6ebb38IfInit14()
	if __ractx._ra5c6ebb38Cond13() {
		__ractx._ra5c6ebb38Then15()
	}
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step17() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Read("a.txt")
}
