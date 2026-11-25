package filesystem

import (
	"fmt"
	"strings"
)

func (m *Manager) editCurrent(path, old string) (result1 string, result2 error) {
	__ractx := &_radd5a01a1Ctx{v0: m, v1: path, v2: old}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_radd5a01a1RecoverReturn(value)
	}()
	defer func() {
		_radd5a01a1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _radd5a01a1Ctx struct {
	v0     *Manager
	v1     string
	v2     string
	t3     string
	t4     error
	v5     string
	v6     error
	v7     int
	defers []func()
}

func (__ractx *_radd5a01a1Ctx) _radd5a01a1Step1() {
	__ractx.v5, __ractx.v6 = __ractx.v0.world.Read(__ractx.v1)
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Cond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Then4() {
	{
		__ractx.t3, __ractx.t4 = "", __ractx.v6
		panic(_radd5a01a1Return)
	}
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1If2() {
	if __ractx._radd5a01a1Cond3() {
		__ractx._radd5a01a1Then4()
	}
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Step5() {
	__ractx.v7 = strings.Count(__ractx.v5, __ractx.v2)
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Case7() bool {
	return __ractx.v7 == 0
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1CaseBody8() {
	{
		__ractx.t3, __ractx.t4 = "", fmt.Errorf("edit: old text not found in %s", __ractx.v1)
		panic(_radd5a01a1Return)
	}
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Case9() bool {
	return __ractx.v7 > 1
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1CaseBody10() {
	{
		__ractx.t3, __ractx.t4 = "",
			fmt.Errorf("edit: old text occurs %d times in %s; make it unique", __ractx.v7, __ractx.v1)
		panic(_radd5a01a1Return)
	}
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1SwitchEnd11() {
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Case12() {
	if __ractx._radd5a01a1Case9() {
		__ractx._radd5a01a1CaseBody10()
		return
	} else {
		__ractx._radd5a01a1SwitchEnd11()
	}
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Case13() {
	if __ractx._radd5a01a1Case7() {
		__ractx._radd5a01a1CaseBody8()
		return
	} else {
		__ractx._radd5a01a1Case12()
	}
}
func (__ractx *_radd5a01a1Ctx) _radd5a01a1Switch6() {
	__ractx._radd5a01a1Case13()
}
