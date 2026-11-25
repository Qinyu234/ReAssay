package bash

import "errors"

func (__ractx *_ra58cc867aCtx) _ra58cc867aThen30() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("pipe stage grep takes one pattern")
		panic(_ra58cc867aReturn)
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aIf28() {
	if __ractx._ra58cc867aCond29() {
		__ractx._ra58cc867aThen30()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCond32() bool {
	return __ractx.v0[__ractx.v4] == ""
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aThen33() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("grep needs a pattern")
		panic(_ra58cc867aReturn)
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aIf31() {
	if __ractx._ra58cc867aCond32() {
		__ractx._ra58cc867aThen33()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aStep34() {
	__ractx.v3.needle = __ractx.v0[__ractx.v4]
}
func (__ractx *_ra58cc867aCtx) execute() {
	__ractx._ra58cc867aStep1()
	__ractx._ra58cc867aStep2()
	__ractx._ra58cc867aFor3()
	__ractx._ra58cc867aIf28()
	__ractx._ra58cc867aIf31()
	__ractx._ra58cc867aStep34()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra58cc867aReturn)
	}
}

var _ra58cc867aReturn = &struct{}{}

type _ra58cc867aLoop struct {
	id        int
	breakLoop bool
}

func _ra58cc867aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra58cc867aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra58cc867aReturn {
		panic(value)
	}
}
func _ra58cc867aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra58cc867aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra58cc867aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra58cc867aLoop)
	if !_ra58cc867aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra58cc867aLoopMatches(signal _ra58cc867aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra58cc867aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
