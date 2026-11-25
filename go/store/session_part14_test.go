package store

import "testing"

func _raf70f58b2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSessionKillOnLoadedSession(t *testing.T) {
	__ractx := &_ra815604c1Ctx{v0: t}
	defer func() {
		value := recover()
		_ra815604c1RecoverReturn(value)
	}()
	defer func() {
		_ra815604c1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra815604c1Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     error
	v5     *Session
	v6     error
	v7     *Session
	defers []func()
}

func (__ractx *_ra815604c1Ctx) _ra815604c1Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/a`, "deepseek", "flash")
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then5() {
	__ractx._ra815604c1Step6()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If3() {
	if __ractx._ra815604c1Cond4() {
		__ractx._ra815604c1Then5()
	}
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra815604c1Ctx) _ra815604c1IfInit9() {
	__ractx.v4 = __ractx.v2.Append(Event{Role: "user", Content: "ask"})
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then10() {
	__ractx._ra815604c1Step11()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If7() {
	__ractx._ra815604c1IfInit9()
	if __ractx._ra815604c1Cond8() {
		__ractx._ra815604c1Then10()
	}
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then15() {
	__ractx._ra815604c1Step16()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If13() {
	if __ractx._ra815604c1Cond14() {
		__ractx._ra815604c1Then15()
	}
}
