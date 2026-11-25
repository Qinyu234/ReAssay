package world

import (
	"errors"
	"os"
)

func (__ractx *_ra2b1a130Ctx) _ra2b1a130Cond20() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130IfInit21() {
	__ractx.v7 = os.Symlink(__ractx.v3, __ractx.v6)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step23() {
	__ractx.v0.Skipf("cannot create a symlink; skipping the symlink case: %v", __ractx.v7)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Then22() {
	__ractx._ra2b1a130Step23()
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130If19() {
	__ractx._ra2b1a130IfInit21()
	if __ractx._ra2b1a130Cond20() {
		__ractx._ra2b1a130Then22()
	}
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Cond25() bool {
	return !errors.Is(__ractx.v8, ErrNotRegular)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130IfInit26() {
	__ractx.v8 = checkRegular(__ractx.v6)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step28() {
	__ractx.v0.Fatalf("checkRegular(symlink) = %v, want ErrNotRegular", __ractx.v8)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Then27() {
	__ractx._ra2b1a130Step28()
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130If24() {
	__ractx._ra2b1a130IfInit26()
	if __ractx._ra2b1a130Cond25() {
		__ractx._ra2b1a130Then27()
	}
}
func (__ractx *_ra2b1a130Ctx) execute() {
	__ractx._ra2b1a130Step1()
	__ractx._ra2b1a130If2()
	__ractx._ra2b1a130Step7()
	__ractx._ra2b1a130If8()
	__ractx._ra2b1a130If13()
	__ractx._ra2b1a130Step18()
	__ractx._ra2b1a130If19()
	__ractx._ra2b1a130If24()
}

var _ra2b1a130Return = &struct{}{}

type _ra2b1a130Loop struct {
	id        int
	breakLoop bool
}

func _ra2b1a130RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2b1a130RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2b1a130Return {
		panic(value)
	}
}
func _ra2b1a130RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2b1a130RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2b1a130RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2b1a130Loop)
	if !_ra2b1a130LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2b1a130LoopMatches(signal _ra2b1a130Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
