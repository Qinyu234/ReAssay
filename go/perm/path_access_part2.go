package perm

import "fmt"

func (__ractx *_ra59445e3bCtx) _ra59445e3bThen11() {
	{
		__ractx.t2 = fmt.Errorf("denied path %q: %v", __ractx.v1, __ractx.v5)
		panic(_ra59445e3bReturn)
	}
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bIf8() {
	__ractx._ra59445e3bIfInit10()
	if __ractx._ra59445e3bCond9() {
		__ractx._ra59445e3bThen11()
	}
}
func (__ractx *_ra59445e3bCtx) execute() {
	__ractx._ra59445e3bIf1()
	__ractx._ra59445e3bStep4()
	__ractx._ra59445e3bIf5()
	__ractx._ra59445e3bIf8()
	{
		__ractx.t2 = nil
		panic(_ra59445e3bReturn)
	}
}

var _ra59445e3bReturn = &struct{}{}

type _ra59445e3bLoop struct {
	id        int
	breakLoop bool
}

func _ra59445e3bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra59445e3bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra59445e3bReturn {
		panic(value)
	}
}
func _ra59445e3bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra59445e3bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra59445e3bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra59445e3bLoop)
	if !_ra59445e3bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra59445e3bLoopMatches(signal _ra59445e3bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra59445e3bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra59445e3bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
