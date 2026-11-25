package main

import "fmt"

func (__ractx *_raa008ff8aCtx) _raa008ff8aStep20() {
	__ractx.v7 = append(__ractx.v7, __ractx.v9)
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aThen19() {
	__ractx._raa008ff8aStep20()
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aIf17() {
	if __ractx._raa008ff8aCond18() {
		__ractx._raa008ff8aThen19()
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aLoop12() {
	__ractx._raa008ff8aStep13()
	__ractx._raa008ff8aIf14()
	__ractx._raa008ff8aIf17()
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aRange10() {
	__ractx._raa008ff8aRangeValue11()
	for _, __ractx.v8 = range __ractx.t12 {
		if _raa008ff8aRunLoop(1, func() {
			__ractx._raa008ff8aLoop12()
		}) {
			return
		}
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aCond22() bool {
	return len(__ractx.v7) == 0
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aThen23() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("no fixture matches -only %q", __ractx.v1)
		panic(_raa008ff8aReturn)
	}
}
func (__ractx *_raa008ff8aCtx) _raa008ff8aIf21() {
	if __ractx._raa008ff8aCond22() {
		__ractx._raa008ff8aThen23()
	}
}
func (__ractx *_raa008ff8aCtx) execute() {
	__ractx._raa008ff8aIf1()
	__ractx._raa008ff8aStep5()
	__ractx._raa008ff8aIf6()
	__ractx._raa008ff8aStep9()
	__ractx._raa008ff8aRange10()
	__ractx._raa008ff8aIf21()
	{
		__ractx.t2, __ractx.t3 = __ractx.v7, nil
		panic(_raa008ff8aReturn)
	}
}

var _raa008ff8aReturn = &struct{}{}

type _raa008ff8aLoop struct {
	id        int
	breakLoop bool
}

func _raa008ff8aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa008ff8aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa008ff8aReturn {
		panic(value)
	}
}
func _raa008ff8aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa008ff8aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa008ff8aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa008ff8aLoop)
	if !_raa008ff8aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa008ff8aLoopMatches(signal _raa008ff8aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
