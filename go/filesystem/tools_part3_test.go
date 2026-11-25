package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func (__ractx *_raa16f41a8Ctx) execute() {
	__ractx._raa16f41a8Step1()
	__ractx._raa16f41a8If2()
	__ractx._raa16f41a8If6()
	__ractx._raa16f41a8If10()
	__ractx._raa16f41a8If14()
	__ractx._raa16f41a8Step19()
	__ractx._raa16f41a8If20()
	__ractx._raa16f41a8If24()
	__ractx._raa16f41a8If28()
	__ractx._raa16f41a8If33()
}

var _raa16f41a8Return = &struct{}{}

type _raa16f41a8Loop struct {
	id        int
	breakLoop bool
}

func _raa16f41a8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa16f41a8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa16f41a8Return {
		panic(value)
	}
}
func _raa16f41a8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa16f41a8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa16f41a8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa16f41a8Loop)
	if !_raa16f41a8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa16f41a8LoopMatches(signal _raa16f41a8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa16f41a8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa16f41a8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteOverwritesAndUndoRestores(t *testing.T) {
	__ractx := &_rafca02ff6Ctx{v0: t}
	defer func() {
		value := recover()
		_rafca02ff6RecoverReturn(value)
	}()
	defer func() {
		_rafca02ff6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafca02ff6Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     error
	v7     string
	defers []func()
}

func (__ractx *_rafca02ff6Ctx) _rafca02ff6Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "old"})
}
func (__ractx *_rafca02ff6Ctx) _rafca02ff6Step2() {
	__ractx.v4 = __ractx.v1.Write(context.Background(), "a.txt", "new", "")
}
