package perm

import "reassay/auth"

func (__ractx *_ra29f5499dCtx) _ra29f5499dThen14() {
	__ractx._ra29f5499dStep15()
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dIf12() {
	if __ractx._ra29f5499dCond13() {
		__ractx._ra29f5499dThen14()
	}
}
func (__ractx *_ra29f5499dCtx) execute() {
	__ractx._ra29f5499dStep1()
	__ractx._ra29f5499dIf2()
	__ractx._ra29f5499dIf5()
	__ractx._ra29f5499dIf8()
	__ractx._ra29f5499dStep11()
	__ractx._ra29f5499dIf12()
	{
		__ractx.t3, __ractx.t4 = __ractx.v7, nil
		panic(_ra29f5499dReturn)
	}
}

var _ra29f5499dReturn = &struct{}{}

type _ra29f5499dLoop struct {
	id        int
	breakLoop bool
}

func _ra29f5499dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra29f5499dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra29f5499dReturn {
		panic(value)
	}
}
func _ra29f5499dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra29f5499dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra29f5499dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra29f5499dLoop)
	if !_ra29f5499dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra29f5499dLoopMatches(signal _ra29f5499dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra29f5499dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra29f5499dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (c Capability) Rights() auth.Rights {
	return c.rights
}
func (c Capability) Allows(kind Kind, scope Scope) (result1 error) {
	__ractx := &_ra3108d118Ctx{v0: c, v1: kind, v2: scope}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra3108d118RecoverReturn(value)
	}()
	defer func() {
		_ra3108d118RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
