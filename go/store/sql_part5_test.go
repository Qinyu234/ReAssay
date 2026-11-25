package store

import "testing"

func _rac03fe994Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAppendAndLoad(t *testing.T) {
	__ractx := &_rad9bb9e11Ctx{v0: t}
	defer func() {
		value := recover()
		_rad9bb9e11RecoverReturn(value)
	}()
	defer func() {
		_rad9bb9e11RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad9bb9e11Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     error
	v5     *Session
	v6     Event
	v7     string
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then5() {
	__ractx._rad9bb9e11Step6()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If3() {
	if __ractx._rad9bb9e11Cond4() {
		__ractx._rad9bb9e11Then5()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11IfInit9() {
	__ractx.v4 = __ractx.v2.Append(Event{Role: "user", Content: "ask"},
		Event{Role: "assistant", Content: "answer", Input: 10, Output: 5})
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then10() {
	__ractx._rad9bb9e11Step11()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If7() {
	__ractx._rad9bb9e11IfInit9()
	if __ractx._rad9bb9e11Cond8() {
		__ractx._rad9bb9e11Then10()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then15() {
	__ractx._rad9bb9e11Step16()
}
