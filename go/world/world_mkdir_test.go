package world

import "testing"

func TestMkdirNeedsParent(t *testing.T) {
	__ractx := &_ra7e583ed7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7e583ed7RecoverReturn(value)
	}()
	defer func() {
		_ra7e583ed7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7e583ed7Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Cond3() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7IfInit4() {
	__ractx.v2 = __ractx.v1.CreateDir("a/b")
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Step6() {
	__ractx.v0.Fatal("mkdir without parent succeeded")
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Then5() {
	__ractx._ra7e583ed7Step6()
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7If2() {
	__ractx._ra7e583ed7IfInit4()
	if __ractx._ra7e583ed7Cond3() {
		__ractx._ra7e583ed7Then5()
	}
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7IfInit9() {
	__ractx.v3 = __ractx.v1.CreateDir("a")
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Step11() {
	__ractx.v0.Fatalf("mkdir a: %v", __ractx.v3)
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Then10() {
	__ractx._ra7e583ed7Step11()
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7If7() {
	__ractx._ra7e583ed7IfInit9()
	if __ractx._ra7e583ed7Cond8() {
		__ractx._ra7e583ed7Then10()
	}
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Cond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7IfInit14() {
	__ractx.v4 = __ractx.v1.CreateDir("a/b")
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Step16() {
	__ractx.v0.Fatalf("mkdir a/b: %v", __ractx.v4)
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7Then15() {
	__ractx._ra7e583ed7Step16()
}
func (__ractx *_ra7e583ed7Ctx) _ra7e583ed7If12() {
	__ractx._ra7e583ed7IfInit14()
	if __ractx._ra7e583ed7Cond13() {
		__ractx._ra7e583ed7Then15()
	}
}
func (__ractx *_ra7e583ed7Ctx) execute() {
	__ractx._ra7e583ed7Step1()
	__ractx._ra7e583ed7If2()
	__ractx._ra7e583ed7If7()
	__ractx._ra7e583ed7If12()
}

var _ra7e583ed7Return = &struct{}{}
