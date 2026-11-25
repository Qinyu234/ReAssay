package perm

import "fmt"

func (__ractx *_ra92f18712Ctx) _ra92f18712Then15() {
	{
		__ractx.t2, __ractx.t3 = Capability{},
			fmt.Errorf("invalid permission: the delegate kind must match the Delegate capability")
		panic(_ra92f18712Return)
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712If13() {
	if __ractx._ra92f18712Cond14() {
		__ractx._ra92f18712Then15()
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Cond17() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra92f18712Ctx) _ra92f18712IfInit18() {
	__ractx.v5 = scopeWithin(__ractx.v0.scope, __ractx.v1.scope)
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Then19() {
	{
		__ractx.t2, __ractx.t3 = Capability{}, __ractx.v5
		panic(_ra92f18712Return)
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712If16() {
	__ractx._ra92f18712IfInit18()
	if __ractx._ra92f18712Cond17() {
		__ractx._ra92f18712Then19()
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Cond21() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra92f18712Ctx) _ra92f18712IfInit22() {
	__ractx.v6 = __ractx.v1.rights.Within(__ractx.v0.rights)
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Then23() {
	{
		__ractx.t2, __ractx.t3 = Capability{}, __ractx.v6
		panic(_ra92f18712Return)
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712If20() {
	__ractx._ra92f18712IfInit22()
	if __ractx._ra92f18712Cond21() {
		__ractx._ra92f18712Then23()
	}
}
func (__ractx *_ra92f18712Ctx) execute() {
	__ractx._ra92f18712Range1()
	__ractx._ra92f18712If10()
	__ractx._ra92f18712If13()
	__ractx._ra92f18712If16()
	__ractx._ra92f18712If20()
	{
		__ractx.t2, __ractx.t3 = cloneCapability(__ractx.v1), nil
		panic(_ra92f18712Return)
	}
}

var _ra92f18712Return = &struct{}{}

type _ra92f18712Loop struct {
	id        int
	breakLoop bool
}

func _ra92f18712RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra92f18712RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra92f18712Return {
		panic(value)
	}
}
func _ra92f18712RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra92f18712RecoverLoop(id, recover())
	}()
	fn()
	return
}
