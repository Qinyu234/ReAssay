package store

import "testing"

func TestResumeSameCombo(t *testing.T) {
	__ractx := &_rafd99d5a2Ctx{v0: t}
	defer func() {
		value := recover()
		_rafd99d5a2RecoverReturn(value)
	}()
	defer func() {
		_rafd99d5a2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafd99d5a2Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     *Session
	defers []func()
}

func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Then5() {
	__ractx._rafd99d5a2Step6()
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2If3() {
	if __ractx._rafd99d5a2Cond4() {
		__ractx._rafd99d5a2Then5()
	}
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Step7() {
	__ractx.v4, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Cond9() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Then10() {
	__ractx._rafd99d5a2Step11()
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2If8() {
	if __ractx._rafd99d5a2Cond9() {
		__ractx._rafd99d5a2Then10()
	}
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Cond13() bool {
	return __ractx.v2.ID() != __ractx.v4.ID()
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Step15() {
	__ractx.v0.Fatalf("the same combination should continue the same session, got %q and %q",
		__ractx.v2.ID(), __ractx.v4.ID())
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2Then14() {
	__ractx._rafd99d5a2Step15()
}
func (__ractx *_rafd99d5a2Ctx) _rafd99d5a2If12() {
	if __ractx._rafd99d5a2Cond13() {
		__ractx._rafd99d5a2Then14()
	}
}
func (__ractx *_rafd99d5a2Ctx) execute() {
	__ractx._rafd99d5a2Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rafd99d5a2Step2()
	__ractx._rafd99d5a2If3()
	__ractx._rafd99d5a2Step7()
	__ractx._rafd99d5a2If8()
	__ractx._rafd99d5a2If12()
}

var _rafd99d5a2Return = &struct{}{}
