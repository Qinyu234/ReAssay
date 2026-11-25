package bash

import "errors"

func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase19() {
	if __ractx._ra4381bb9aCase11() {
		__ractx._ra4381bb9aCaseBody12()
		return
	} else {
		__ractx._ra4381bb9aCase18()
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase20() {
	if __ractx._ra4381bb9aCase8() {
		__ractx._ra4381bb9aCaseBody9()
		return
	} else {
		__ractx._ra4381bb9aCase19()
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aSwitch7() {
	__ractx.t5 = __ractx.v0[0]
	__ractx._ra4381bb9aCase20()
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCaseBody6() {
	__ractx._ra4381bb9aSwitch7()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra4381bb9aReturn)
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aSwitchEnd21() {
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase22() {
	if __ractx._ra4381bb9aCase5() {
		__ractx._ra4381bb9aCaseBody6()
		return
	} else {
		__ractx._ra4381bb9aSwitchEnd21()
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase23() {
	if __ractx._ra4381bb9aCase3() {
		__ractx._ra4381bb9aCaseBody4()
		return
	} else {
		__ractx._ra4381bb9aCase22()
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aSwitch2() {
	__ractx._ra4381bb9aCase23()
}
func (__ractx *_ra4381bb9aCtx) execute() {
	__ractx._ra4381bb9aStep1()
	__ractx._ra4381bb9aSwitch2()
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("wc takes -l, -w or -c")
		panic(_ra4381bb9aReturn)
	}
}

var _ra4381bb9aReturn = &struct{}{}

type _ra4381bb9aLoop struct {
	id        int
	breakLoop bool
}

func _ra4381bb9aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4381bb9aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4381bb9aReturn {
		panic(value)
	}
}
func _ra4381bb9aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4381bb9aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4381bb9aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4381bb9aLoop)
	if !_ra4381bb9aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4381bb9aLoopMatches(signal _ra4381bb9aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
