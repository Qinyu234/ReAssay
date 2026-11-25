package perm

import "fmt"

func _ra8e75bc19RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8e75bc19RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8e75bc19Return {
		panic(value)
	}
}
func _ra8e75bc19RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8e75bc19RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8e75bc19RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8e75bc19Loop)
	if !_ra8e75bc19LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8e75bc19LoopMatches(signal _ra8e75bc19Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8e75bc19All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8e75bc19Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func idWithin(label, parent, child string) (result1 error) {
	__ractx := &_racfbda90eCtx{v0: label, v1: parent, v2: child}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_racfbda90eRecoverReturn(value)
	}()
	defer func() {
		_racfbda90eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racfbda90eCtx struct {
	v0     string
	v1     string
	v2     string
	t3     error
	defers []func()
}

func (__ractx *_racfbda90eCtx) _racfbda90eCond2() bool {
	return __ractx.v1 == ""
}
func (__ractx *_racfbda90eCtx) _racfbda90eThen3() {
	{
		__ractx.t3 = nil
		panic(_racfbda90eReturn)
	}
}
func (__ractx *_racfbda90eCtx) _racfbda90eIf1() {
	if __ractx._racfbda90eCond2() {
		__ractx._racfbda90eThen3()
	}
}
func (__ractx *_racfbda90eCtx) _racfbda90eCond5() bool {
	return __ractx.v2 == ""
}
func (__ractx *_racfbda90eCtx) _racfbda90eThen6() {
	{
		__ractx.t3 = fmt.Errorf("permission escalation: the %s scope is empty; the parent scope is %q",
			__ractx.v0, __ractx.v1)
		panic(_racfbda90eReturn)
	}
}
