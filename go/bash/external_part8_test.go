package bash

import (
	"path/filepath"
	"reassay/world"
	"testing"
)

func _raf40752f5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf40752f5Return {
		panic(value)
	}
}
func _raf40752f5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf40752f5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf40752f5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf40752f5Loop)
	if !_raf40752f5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf40752f5LoopMatches(signal _raf40752f5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf40752f5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf40752f5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestGuardRejectsNewLinks(t *testing.T) {
	__ractx := &_raf1e82c24Ctx{v0: t}
	defer func() {
		value := recover()
		_raf1e82c24RecoverReturn(value)
	}()
	defer func() {
		_raf1e82c24RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf1e82c24Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     string
	v4     error
	v5     []string
	v6     string
	v7     []world.Pair
	v8     error
	defers []func()
}

func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Then4() {
	__ractx._raf1e82c24Step5()
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24If2() {
	if __ractx._raf1e82c24Cond3() {
		__ractx._raf1e82c24Then4()
	}
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Step6() {
	__ractx.v3 = filepath.Join(__ractx.v1.Root(), "target")
}
func (__ractx *_raf1e82c24Ctx) _raf1e82c24Cond8() bool {
	return __ractx.v4 != nil
}
