package kernel

import "fmt"

func (__ractx *_ra99faedafCtx) _ra99faedafThen16() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("kernel: clock: %w", __ractx.v4)
		panic(_ra99faedafReturn)
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafIf14() {
	if __ractx._ra99faedafCond15() {
		__ractx._ra99faedafThen16()
	}
}
func (__ractx *_ra99faedafCtx) execute() {
	__ractx._ra99faedafStep1()
	__ractx._ra99faedafIf2()
	__ractx._ra99faedafStep5()
	__ractx._ra99faedafIf6()
	__ractx._ra99faedafIf9()
	__ractx._ra99faedafStep13()
	__ractx._ra99faedafIf14()
	{
		__ractx.t1, __ractx.t2 = &K{world: __ractx.v3, chain: __ractx.v6, clock: __ractx.v8}, nil
		panic(_ra99faedafReturn)
	}
}

var _ra99faedafReturn = &struct{}{}

type _ra99faedafLoop struct {
	id        int
	breakLoop bool
}

func _ra99faedafRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra99faedafRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra99faedafReturn {
		panic(value)
	}
}
func _ra99faedafRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra99faedafRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra99faedafRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra99faedafLoop)
	if !_ra99faedafLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra99faedafLoopMatches(signal _ra99faedafLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra99faedafAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra99faedafAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
