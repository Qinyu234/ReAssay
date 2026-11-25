package filesystem

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra8067fe41Ctx) _ra8067fe41If15() {
	if __ractx._ra8067fe41Cond16() {
		__ractx._ra8067fe41Then17()
	}
}
func (__ractx *_ra8067fe41Ctx) _ra8067fe41Step19() {
	_ = __ractx.v2
}
func (__ractx *_ra8067fe41Ctx) execute() {
	__ractx._ra8067fe41Step1()
	__ractx._ra8067fe41Range2()
	__ractx._ra8067fe41Step10()
	__ractx._ra8067fe41If11()
	__ractx._ra8067fe41If15()
	__ractx._ra8067fe41Step19()
}

var _ra8067fe41Return = &struct{}{}

type _ra8067fe41Loop struct {
	id        int
	breakLoop bool
}

func _ra8067fe41RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8067fe41RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8067fe41Return {
		panic(value)
	}
}
func _ra8067fe41RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8067fe41RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8067fe41RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8067fe41Loop)
	if !_ra8067fe41LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8067fe41LoopMatches(signal _ra8067fe41Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8067fe41All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8067fe41Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExternalProgramWritesAreRecorded(t *testing.T) {
	__ractx := &_ra285c1380Ctx{v0: t}
	defer func() {
		value := recover()
		_ra285c1380RecoverReturn(value)
	}()
	defer func() {
		_ra285c1380RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra285c1380Ctx struct {
	v0     *testing.T
	v1     string
	v2     *Manager
	v3     *world.World
	v4     *world.Chain
	v5     *world.Snapshot
	v6     error
	v7     Reply
	v8     []world.Record
	v9     []byte
	defers []func()
}
