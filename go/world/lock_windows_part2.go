package world

import (
	"syscall"
	"time"
)

func (__ractx *_raa495ab8bCtx) _raa495ab8bIf16() {
	if __ractx._raa495ab8bCond17() {
		__ractx._raa495ab8bThen18()
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bStep19() {
	time.Sleep(2 * time.Millisecond)
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bLoop7() {
	__ractx._raa495ab8bStep8()
	__ractx._raa495ab8bIf9()
	__ractx._raa495ab8bIf13()
	__ractx._raa495ab8bIf16()
	__ractx._raa495ab8bStep19()
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bFor6() {
	for {
		if _raa495ab8bRunLoop(1, func() {
			__ractx._raa495ab8bLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_raa495ab8bCtx) execute() {
	__ractx._raa495ab8bStep1()
	__ractx._raa495ab8bIf2()
	__ractx._raa495ab8bStep5()
	__ractx._raa495ab8bFor6()
}

var _raa495ab8bReturn = &struct{}{}

type _raa495ab8bLoop struct {
	id        int
	breakLoop bool
}

func _raa495ab8bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa495ab8bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa495ab8bReturn {
		panic(value)
	}
}
func _raa495ab8bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa495ab8bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa495ab8bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa495ab8bLoop)
	if !_raa495ab8bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa495ab8bLoopMatches(signal _raa495ab8bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa495ab8bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa495ab8bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (l *fileLock) release() {
	if !l.held {
		return
	}
	syscall.CloseHandle(l.h)
	l.held = false
}
