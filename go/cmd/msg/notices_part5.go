package main

import (
	"os/user"
	"strings"
)

func _ra72899cf3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra72899cf3Return {
		panic(value)
	}
}
func _ra72899cf3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra72899cf3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra72899cf3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra72899cf3Loop)
	if !_ra72899cf3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra72899cf3LoopMatches(signal _ra72899cf3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra72899cf3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra72899cf3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func defaultOwner() (result1 string) {
	__ractx := &_ra2dbd8c62Ctx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		_ra2dbd8c62RecoverReturn(value)
	}()
	defer func() {
		_ra2dbd8c62RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2dbd8c62Ctx struct {
	t0     string
	v1     *user.User
	v2     error
	v3     string
	v4     int
	defers []func()
}

func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Cond2() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62IfInit3() {
	__ractx.v1, __ractx.v2 = user.Current()
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Step5() {
	__ractx.v3 = __ractx.v1.Username
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Cond7() bool {
	return __ractx.v4 >= 0
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62IfInit8() {
	__ractx.v4 = strings.LastIndexAny(__ractx.v3, `\/`)
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Step10() {
	__ractx.v3 = __ractx.v3[__ractx.v4+1:]
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62Then9() {
	__ractx._ra2dbd8c62Step10()
}
func (__ractx *_ra2dbd8c62Ctx) _ra2dbd8c62If6() {
	__ractx._ra2dbd8c62IfInit8()
	if __ractx._ra2dbd8c62Cond7() {
		__ractx._ra2dbd8c62Then9()
	}
}
