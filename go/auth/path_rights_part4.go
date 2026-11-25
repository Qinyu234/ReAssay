package auth

import "fmt"

func (__ractx *_ra403d870aCtx) _ra403d870aCond22() bool {
	return matchesPattern(__ractx.v3, __ractx.v6)
}
func (__ractx *_ra403d870aCtx) _ra403d870aThen23() {
	{
		__ractx.t2 = nil
		panic(_ra403d870aReturn)
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aIf21() {
	if __ractx._ra403d870aCond22() {
		__ractx._ra403d870aThen23()
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aLoop16() {
	__ractx._ra403d870aStep17()
	__ractx._ra403d870aIf18()
	__ractx._ra403d870aIf21()
}
func (__ractx *_ra403d870aCtx) _ra403d870aRange14() {
	__ractx._ra403d870aRangeValue15()
	for _, __ractx.v5 = range __ractx.t9 {
		if _ra403d870aRunLoop(1, func() {
			__ractx._ra403d870aLoop16()
		}) {
			return
		}
	}
}
func (__ractx *_ra403d870aCtx) execute() {
	__ractx._ra403d870aIf1()
	__ractx._ra403d870aIf4()
	__ractx._ra403d870aIf7()
	__ractx._ra403d870aStep10()
	__ractx._ra403d870aIf11()
	__ractx._ra403d870aRange14()
	{
		__ractx.t2 = fmt.Errorf("write denied for %q: does not match this session's write patterns %s",
			__ractx.v1, formatList(__ractx.v0.write))
		panic(_ra403d870aReturn)
	}
}

var _ra403d870aReturn = &struct{}{}

type _ra403d870aLoop struct {
	id        int
	breakLoop bool
}

func _ra403d870aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra403d870aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra403d870aReturn {
		panic(value)
	}
}
func _ra403d870aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra403d870aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra403d870aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra403d870aLoop)
	if !_ra403d870aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra403d870aLoopMatches(signal _ra403d870aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra403d870aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra403d870aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
