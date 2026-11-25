package filesystem

import (
	"reassay/world"
	"testing"
)

func _ra8bbd4c1fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8bbd4c1fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8bbd4c1fReturn {
		panic(value)
	}
}
func _ra8bbd4c1fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8bbd4c1fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8bbd4c1fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8bbd4c1fLoop)
	if !_ra8bbd4c1fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8bbd4c1fLoopMatches(signal _ra8bbd4c1fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8bbd4c1fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8bbd4c1fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCpOverwritesAndUndoRestores(t *testing.T) {
	__ractx := &_ra495ccb5fCtx{v0: t}
	defer func() {
		value := recover()
		_ra495ccb5fRecoverReturn(value)
	}()
	defer func() {
		_ra495ccb5fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra495ccb5fCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     string
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_ra495ccb5fCtx) _ra495ccb5fStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fStep2() {
	runScript(__ractx.v0, __ractx.v1, "cp a.txt b.txt")
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fCond4() bool {
	return __ractx.v4 != "a\n"
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fIfInit5() {
	__ractx.v4 = readFile(__ractx.v0, __ractx.v2, "b.txt")
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fStep7() {
	__ractx.v0.Fatalf("content = %q", __ractx.v4)
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fThen6() {
	__ractx._ra495ccb5fStep7()
}
