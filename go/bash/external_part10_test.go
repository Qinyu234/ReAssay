package bash

import (
	"runtime"
	"testing"
)

func (__ractx *_raf1e82c24Ctx) _raf1e82c24If28() {
	if __ractx._raf1e82c24Cond29() {
		__ractx._raf1e82c24Then30()
	}
}
func (__ractx *_raf1e82c24Ctx) execute() {
	__ractx._raf1e82c24Step1()
	__ractx._raf1e82c24If2()
	__ractx._raf1e82c24Step6()
	__ractx._raf1e82c24If7()
	__ractx._raf1e82c24Step12()
	__ractx._raf1e82c24Step13()
	__ractx._raf1e82c24Step14()
	__ractx._raf1e82c24If15()
	__ractx._raf1e82c24If24()
	__ractx._raf1e82c24If28()
}

var _raf1e82c24Return = &struct{}{}

type _raf1e82c24Loop struct {
	id        int
	breakLoop bool
}

func _raf1e82c24RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf1e82c24RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf1e82c24Return {
		panic(value)
	}
}
func _raf1e82c24RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf1e82c24RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf1e82c24RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf1e82c24Loop)
	if !_raf1e82c24LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf1e82c24LoopMatches(signal _raf1e82c24Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf1e82c24All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf1e82c24Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func markerCommand(marker string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/c", "echo marker>" + marker}
	}
	return []string{"sh", "-c", "echo marker > " + marker}
}
func TestExternalRefusesOverFileLimitBeforeRun(t *testing.T) {
	__ractx := &_ra470bc1aCtx{v0: t}
	defer func() {
		value := recover()
		_ra470bc1aRecoverReturn(value)
	}()
	defer func() {
		_ra470bc1aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
