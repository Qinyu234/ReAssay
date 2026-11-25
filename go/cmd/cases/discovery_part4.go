package main

import "reassay/cases"

func (__ractx *_raeace119bCtx) _raeace119bIf13() {
	if __ractx._raeace119bCond14() {
		__ractx._raeace119bThen15()
	}
}
func (__ractx *_raeace119bCtx) _raeace119bCond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raeace119bCtx) _raeace119bIfInit18() {
	__ractx.v8 = cases.CheckFixtureFiles(__ractx.v5, __ractx.v6)
}
func (__ractx *_raeace119bCtx) _raeace119bThen19() {
	{
		__ractx.t1 = __ractx.v8
		panic(_raeace119bReturn)
	}
}
func (__ractx *_raeace119bCtx) _raeace119bIf16() {
	__ractx._raeace119bIfInit18()
	if __ractx._raeace119bCond17() {
		__ractx._raeace119bThen19()
	}
}
func (__ractx *_raeace119bCtx) _raeace119bLoop11() {
	__ractx._raeace119bStep12()
	__ractx._raeace119bIf13()
	__ractx._raeace119bIf16()
}
func (__ractx *_raeace119bCtx) _raeace119bRange9() {
	__ractx._raeace119bRangeValue10()
	for _, __ractx.v5 = range __ractx.t10 {
		if _raeace119bRunLoop(1, func() {
			__ractx._raeace119bLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_raeace119bCtx) execute() {
	__ractx._raeace119bStep1()
	__ractx._raeace119bIf2()
	__ractx._raeace119bIf5()
	__ractx._raeace119bRange9()
	{
		__ractx.t1 = nil
		panic(_raeace119bReturn)
	}
}

var _raeace119bReturn = &struct{}{}

type _raeace119bLoop struct {
	id        int
	breakLoop bool
}

func _raeace119bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raeace119bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raeace119bReturn {
		panic(value)
	}
}
func _raeace119bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raeace119bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raeace119bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raeace119bLoop)
	if !_raeace119bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raeace119bLoopMatches(signal _raeace119bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
