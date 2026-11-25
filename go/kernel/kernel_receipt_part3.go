package kernel

import "fmt"

func (__ractx *_ra145720ecCtx) _ra145720ecIf7() {
	if __ractx._ra145720ecCond8() {
		__ractx._ra145720ecThen9()
	}
}
func (__ractx *_ra145720ecCtx) _ra145720ecCond11() bool {
	return Digest(__ractx.v1) != __ractx.v3
}
func (__ractx *_ra145720ecCtx) _ra145720ecThen12() {
	{
		__ractx.t4 = fmt.Errorf("%w: %s has been modified", ErrConflict, __ractx.v0)
		panic(_ra145720ecReturn)
	}
}
func (__ractx *_ra145720ecCtx) _ra145720ecIf10() {
	if __ractx._ra145720ecCond11() {
		__ractx._ra145720ecThen12()
	}
}
func (__ractx *_ra145720ecCtx) execute() {
	__ractx._ra145720ecIf1()
	__ractx._ra145720ecIf7()
	__ractx._ra145720ecIf10()
	{
		__ractx.t4 = nil
		panic(_ra145720ecReturn)
	}
}

var _ra145720ecReturn = &struct{}{}

type _ra145720ecLoop struct {
	id        int
	breakLoop bool
}

func _ra145720ecRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra145720ecRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra145720ecReturn {
		panic(value)
	}
}
func _ra145720ecRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra145720ecRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra145720ecRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra145720ecLoop)
	if !_ra145720ecLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra145720ecLoopMatches(signal _ra145720ecLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra145720ecAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra145720ecAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
