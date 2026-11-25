package bash

import (
	"reassay/world"
	"testing"
)

func _ra2bf65717RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2bf65717Return {
		panic(value)
	}
}
func _ra2bf65717RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2bf65717RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2bf65717RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2bf65717Loop)
	if !_ra2bf65717LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2bf65717LoopMatches(signal _ra2bf65717Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2bf65717All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2bf65717Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteVerbsSucceedWithExistingParent(t *testing.T) {
	__ractx := &_racc903eb9Ctx{v0: t}
	defer func() {
		value := recover()
		_racc903eb9RecoverReturn(value)
	}()
	defer func() {
		_racc903eb9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racc903eb9Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     error
	v4     error
	v5     string
	v6     int
	v7     []world.Pair
	v8     error
	v9     []string
	v10    string
	v11    error
	defers []func()
	t13    []string
}

func (__ractx *_racc903eb9Ctx) _racc903eb9Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then4() {
	__ractx._racc903eb9Step5()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If2() {
	if __ractx._racc903eb9Cond3() {
		__ractx._racc903eb9Then4()
	}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Cond7() bool {
	return __ractx.v3 != nil
}
