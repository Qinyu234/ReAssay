package perm

import "fmt"

func (__ractx *_racfbda90eCtx) _racfbda90eIf4() {
	if __ractx._racfbda90eCond5() {
		__ractx._racfbda90eThen6()
	}
}
func (__ractx *_racfbda90eCtx) _racfbda90eCond8() bool {
	return __ractx.v2 != __ractx.v1
}
func (__ractx *_racfbda90eCtx) _racfbda90eThen9() {
	{
		__ractx.t3 = fmt.Errorf("permission escalation: the %s scope %q is not within the parent scope %q",
			__ractx.v0, __ractx.v2, __ractx.v1)
		panic(_racfbda90eReturn)
	}
}
func (__ractx *_racfbda90eCtx) _racfbda90eIf7() {
	if __ractx._racfbda90eCond8() {
		__ractx._racfbda90eThen9()
	}
}
func (__ractx *_racfbda90eCtx) execute() {
	__ractx._racfbda90eIf1()
	__ractx._racfbda90eIf4()
	__ractx._racfbda90eIf7()
	{
		__ractx.t3 = nil
		panic(_racfbda90eReturn)
	}
}

var _racfbda90eReturn = &struct{}{}

type _racfbda90eLoop struct {
	id        int
	breakLoop bool
}

func _racfbda90eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racfbda90eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racfbda90eReturn {
		panic(value)
	}
}
func _racfbda90eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racfbda90eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racfbda90eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racfbda90eLoop)
	if !_racfbda90eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racfbda90eLoopMatches(signal _racfbda90eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racfbda90eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racfbda90eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func prefixWithin(parent, child string) (result1 error) {
	__ractx := &_ra38d532c8Ctx{v0: parent, v1: child}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra38d532c8RecoverReturn(value)
	}()
	defer func() {
		_ra38d532c8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
