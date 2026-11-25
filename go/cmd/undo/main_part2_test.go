package main

import (
	"reassay/world"
	"testing"
)

var _ra482a28d1Return = &struct{}{}

type _ra482a28d1Loop struct {
	id        int
	breakLoop bool
}

func _ra482a28d1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra482a28d1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra482a28d1Return {
		panic(value)
	}
}
func _ra482a28d1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra482a28d1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra482a28d1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra482a28d1Loop)
	if !_ra482a28d1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra482a28d1LoopMatches(signal _ra482a28d1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra482a28d1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra482a28d1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestLastGroupOnlyUndoesOneUndoRecord(t *testing.T) {
	__ractx := &_ra2af0bad2Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2af0bad2RecoverReturn(value)
	}()
	defer func() {
		_ra2af0bad2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2af0bad2Ctx struct {
	v0     *testing.T
	v1     string
	v2     *world.World
	v3     error
	v4     *world.Chain
	v5     error
	v6     error
	v7     []world.Record
	v8     error
	v9     []world.Record
	v10    error
	defers []func()
}

func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2, __ractx.v3 = world.Open(__ractx.v1)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then4() {
	__ractx._ra2af0bad2Step5()
}
