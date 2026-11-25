package store

import "testing"

func TestSessionKillAppendsSingleEvent(t *testing.T) {
	__ractx := &_ra3705eda2Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3705eda2RecoverReturn(value)
	}()
	defer func() {
		_ra3705eda2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3705eda2Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     error
	v5     Event
	v6     *Session
	v7     error
	defers []func()
}

func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then5() {
	__ractx._ra3705eda2Step6()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If3() {
	if __ractx._ra3705eda2Cond4() {
		__ractx._ra3705eda2Then5()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond8() bool {
	return __ractx.v2.Killed()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step10() {
	__ractx.v0.Fatal("a new session should not be killed")
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then9() {
	__ractx._ra3705eda2Step10()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If7() {
	if __ractx._ra3705eda2Cond8() {
		__ractx._ra3705eda2Then9()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2IfInit13() {
	__ractx.v4 = __ractx.v2.Kill("user cancelled")
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step15() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then14() {
	__ractx._ra3705eda2Step15()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If11() {
	__ractx._ra3705eda2IfInit13()
	if __ractx._ra3705eda2Cond12() {
		__ractx._ra3705eda2Then14()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond17() bool {
	return !__ractx.v2.Killed()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step19() {
	__ractx.v0.Fatal("Killed should be true after Kill")
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then18() {
	__ractx._ra3705eda2Step19()
}
