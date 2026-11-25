package filesystem

import (
	"reassay/world"
	"testing"
)

type _rae75501ccLoop struct {
	id        int
	breakLoop bool
}

func _rae75501ccRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae75501ccRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae75501ccReturn {
		panic(value)
	}
}
func _rae75501ccRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae75501ccRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae75501ccRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae75501ccLoop)
	if !_rae75501ccLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae75501ccLoopMatches(signal _rae75501ccLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae75501ccAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae75501ccAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestUndoCreatedByCpKeepsHiddenPreImage(t *testing.T) {
	__ractx := &_ra2b865875Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2b865875RecoverReturn(value)
	}()
	defer func() {
		_ra2b865875RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2b865875Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     error
	v5     []byte
	v6     error
	defers []func()
}

func (__ractx *_ra2b865875Ctx) _ra2b865875Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"src": "S\n", "d": "old\n"})
	runScript(__ractx.v0, __ractx.v1, "rm d")
	runScript(__ractx.v0, __ractx.v1, "cp src d")
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2b865875Ctx) _ra2b865875IfInit4() {
	_, __ractx.v4 = __ractx.v3.UndoN(__ractx.v2, 2)
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Step6() {
	__ractx.v0.Fatalf("undo two steps: %v", __ractx.v4)
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Then5() {
	__ractx._ra2b865875Step6()
}
