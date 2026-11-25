package world

import "testing"

func TestUnhideNeedsExistingParent(t *testing.T) {
	__ractx := &_ra56316087Ctx{v0: t}
	defer func() {
		value := recover()
		_ra56316087RecoverReturn(value)
	}()
	defer func() {
		_ra56316087RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra56316087Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     error
	v6     error
	v7     bool
	v8     error
	v9     error
	v10    string
	v11    error
	defers []func()
}

func (__ractx *_ra56316087Ctx) _ra56316087Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit4() {
	__ractx.v2 = __ractx.v1.CreateDir("a")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then5() {
	__ractx._ra56316087Step6()
}
func (__ractx *_ra56316087Ctx) _ra56316087If2() {
	__ractx._ra56316087IfInit4()
	if __ractx._ra56316087Cond3() {
		__ractx._ra56316087Then5()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("a/f", []byte("x"))
}
func (__ractx *_ra56316087Ctx) _ra56316087Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then10() {
	__ractx._ra56316087Step11()
}
func (__ractx *_ra56316087Ctx) _ra56316087If7() {
	__ractx._ra56316087IfInit9()
	if __ractx._ra56316087Cond8() {
		__ractx._ra56316087Then10()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit14() {
	__ractx.v4 = __ractx.v1.Hide("a/f")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step16() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then15() {
	__ractx._ra56316087Step16()
}
func (__ractx *_ra56316087Ctx) _ra56316087If12() {
	__ractx._ra56316087IfInit14()
	if __ractx._ra56316087Cond13() {
		__ractx._ra56316087Then15()
	}
}
