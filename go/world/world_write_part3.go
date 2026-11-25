package world

import "os"

func (__ractx *_rafe68e93aCtx) execute() {
	__ractx._rafe68e93aStep1()
	__ractx._rafe68e93aIf2()
	__ractx._rafe68e93aStep5()
	{
		deferFn := func() {
			if __ractx.v2 != nil {
				__ractx.v3.Close()
				os.Remove(__ractx.v4)
			}
		}
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rafe68e93aIf6()
	__ractx._rafe68e93aIf10()
	__ractx._rafe68e93aIf14()
	__ractx._rafe68e93aIf18()
	__ractx._rafe68e93aIf22()
	__ractx._rafe68e93aIf26()
	{
		__ractx.v2 = nil
		panic(_rafe68e93aReturn)
	}
}

var _rafe68e93aReturn = &struct{}{}

type _rafe68e93aLoop struct {
	id        int
	breakLoop bool
}

func _rafe68e93aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafe68e93aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafe68e93aReturn {
		panic(value)
	}
}
func _rafe68e93aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafe68e93aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafe68e93aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafe68e93aLoop)
	if !_rafe68e93aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafe68e93aLoopMatches(signal _rafe68e93aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafe68e93aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafe68e93aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
