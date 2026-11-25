package reversibility

import (
	"fmt"
	"reassay/world"
)

func _ra4b6aa3ffLoopMatches(signal _ra4b6aa3ffLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4b6aa3ffAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4b6aa3ffAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func classOf(kind world.Kind) (result1 Class, result2 string) {
	__ractx := &_rad48083ddCtx{v0: kind}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rad48083ddRecoverReturn(value)
	}()
	defer func() {
		_rad48083ddRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad48083ddCtx struct {
	v0     world.Kind
	t1     Class
	t2     string
	v3     Class
	v4     bool
	defers []func()
	t6     Class
}

func (__ractx *_rad48083ddCtx) _rad48083ddCond2() bool {
	return __ractx.v4
}
func (__ractx *_rad48083ddCtx) _rad48083ddIfInit3() {
	__ractx.v3, __ractx.v4 = classTable[__ractx.v0]
}
func (__ractx *_rad48083ddCtx) _rad48083ddCase6() bool {
	return __ractx.t6 == Conditional
}
func (__ractx *_rad48083ddCtx) _rad48083ddCaseBody7() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v3,
			fmt.Sprintf("%s can only be restored conditionally and requires a checkpoint", __ractx.v0)
		panic(_rad48083ddReturn)
	}
}
func (__ractx *_rad48083ddCtx) _rad48083ddCase8() bool {
	return __ractx.t6 == Irreversible
}
func (__ractx *_rad48083ddCtx) _rad48083ddCaseBody9() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, fmt.Sprintf("%s happens outside the world and cannot be undone", __ractx.v0)
		panic(_rad48083ddReturn)
	}
}
func (__ractx *_rad48083ddCtx) _rad48083ddSwitchDefault10() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, ""
		panic(_rad48083ddReturn)
	}
}
func (__ractx *_rad48083ddCtx) _rad48083ddCase11() {
	if __ractx._rad48083ddCase8() {
		__ractx._rad48083ddCaseBody9()
		return
	} else {
		__ractx._rad48083ddSwitchDefault10()
	}
}
func (__ractx *_rad48083ddCtx) _rad48083ddCase12() {
	if __ractx._rad48083ddCase6() {
		__ractx._rad48083ddCaseBody7()
		return
	} else {
		__ractx._rad48083ddCase11()
	}
}
func (__ractx *_rad48083ddCtx) _rad48083ddSwitch5() {
	__ractx.t6 = __ractx.v3
	__ractx._rad48083ddCase12()
}
