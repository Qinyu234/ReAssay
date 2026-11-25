package main

import "bytes"

func (__ractx *_ra4d975abfCtx) _ra4d975abfCond13() bool {
	return __ractx.v4 != 2
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfIfInit14() {
	__ractx.v4 = run([]string{"-dir", __ractx.v0.TempDir()}, &__ractx.v1, &__ractx.v2)
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfStep16() {
	__ractx.v0.Fatalf("expected exit 2, got %d", __ractx.v4)
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfThen15() {
	__ractx._ra4d975abfStep16()
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfIf12() {
	__ractx._ra4d975abfIfInit14()
	if __ractx._ra4d975abfCond13() {
		__ractx._ra4d975abfThen15()
	}
}
func (__ractx *_ra4d975abfCtx) execute() {
	{
		__ractx.v1 = *new(bytes.Buffer)
	}
	{
		__ractx.v2 = *new(bytes.Buffer)
	}
	__ractx._ra4d975abfIf1()
	__ractx._ra4d975abfIf6()
	__ractx._ra4d975abfStep10()
	__ractx._ra4d975abfStep11()
	__ractx._ra4d975abfIf12()
}

var _ra4d975abfReturn = &struct{}{}

type _ra4d975abfLoop struct {
	id        int
	breakLoop bool
}

func _ra4d975abfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4d975abfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4d975abfReturn {
		panic(value)
	}
}
func _ra4d975abfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4d975abfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4d975abfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4d975abfLoop)
	if !_ra4d975abfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4d975abfLoopMatches(signal _ra4d975abfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4d975abfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4d975abfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
