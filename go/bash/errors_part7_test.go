package bash

import "runtime"

func (__ractx *_raa1a50c4cCtx) execute() {
	__ractx._raa1a50c4cStep1()
	__ractx._raa1a50c4cIf2()
	__ractx._raa1a50c4cStep6()
	__ractx._raa1a50c4cIf7()
	__ractx._raa1a50c4cStep11()
	__ractx._raa1a50c4cStep12()
	__ractx._raa1a50c4cIf13()
	__ractx._raa1a50c4cIf17()
	__ractx._raa1a50c4cIf21()
	__ractx._raa1a50c4cIf25()
	__ractx._raa1a50c4cIf29()
}

var _raa1a50c4cReturn = &struct{}{}

type _raa1a50c4cLoop struct {
	id        int
	breakLoop bool
}

func _raa1a50c4cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa1a50c4cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa1a50c4cReturn {
		panic(value)
	}
}
func _raa1a50c4cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa1a50c4cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa1a50c4cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa1a50c4cLoop)
	if !_raa1a50c4cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa1a50c4cLoopMatches(signal _raa1a50c4cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa1a50c4cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa1a50c4cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func cwdCommand() (result1 []string) {
	__ractx := &_rac336f5deCtx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		_rac336f5deRecoverReturn(value)
	}()
	defer func() {
		_rac336f5deRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac336f5deCtx struct {
	t0     []string
	v1     error
	v2     error
	defers []func()
}

func (__ractx *_rac336f5deCtx) _rac336f5deCond2() bool {
	return runtime.GOOS == "windows"
}
func (__ractx *_rac336f5deCtx) _rac336f5deCond5() bool {
	return __ractx.v1 == nil
}
