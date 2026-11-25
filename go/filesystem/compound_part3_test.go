package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf36() {
	__ractx._ra39e3cbbfIfInit38()
	if __ractx._ra39e3cbbfCond37() {
		__ractx._ra39e3cbbfThen39()
	}
}
func (__ractx *_ra39e3cbbfCtx) execute() {
	__ractx._ra39e3cbbfStep1()
	__ractx._ra39e3cbbfIf2()
	__ractx._ra39e3cbbfIf6()
	__ractx._ra39e3cbbfStep11()
	__ractx._ra39e3cbbfIf12()
	__ractx._ra39e3cbbfIf16()
	__ractx._ra39e3cbbfStep21()
	__ractx._ra39e3cbbfIf22()
	__ractx._ra39e3cbbfIf26()
	__ractx._ra39e3cbbfStep31()
	__ractx._ra39e3cbbfIf32()
	__ractx._ra39e3cbbfIf36()
}

var _ra39e3cbbfReturn = &struct{}{}

type _ra39e3cbbfLoop struct {
	id        int
	breakLoop bool
}

func _ra39e3cbbfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra39e3cbbfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra39e3cbbfReturn {
		panic(value)
	}
}
func _ra39e3cbbfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra39e3cbbfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra39e3cbbfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra39e3cbbfLoop)
	if !_ra39e3cbbfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra39e3cbbfLoopMatches(signal _ra39e3cbbfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra39e3cbbfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra39e3cbbfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNegatedCompoundInvertsTheWholeGroup(t *testing.T) {
	__ractx := &_raec3de35dCtx{v0: t}
	defer func() {
		value := recover()
		_raec3de35dRecoverReturn(value)
	}()
	defer func() {
		_raec3de35dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raec3de35dCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     error
	v6     bool
	defers []func()
}
