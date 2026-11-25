package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

type _rafca02ff6Loop struct {
	id        int
	breakLoop bool
}

func _rafca02ff6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafca02ff6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafca02ff6Return {
		panic(value)
	}
}
func _rafca02ff6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafca02ff6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafca02ff6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafca02ff6Loop)
	if !_rafca02ff6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafca02ff6LoopMatches(signal _rafca02ff6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafca02ff6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafca02ff6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteCreatesParents(t *testing.T) {
	__ractx := &_rab43b5118Ctx{v0: t}
	defer func() {
		value := recover()
		_rab43b5118RecoverReturn(value)
	}()
	defer func() {
		_rab43b5118RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab43b5118Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_rab43b5118Ctx) _rab43b5118Step1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_rab43b5118Ctx) _rab43b5118Cond3() bool {
	return __ractx.v3.Err != nil
}
func (__ractx *_rab43b5118Ctx) _rab43b5118IfInit4() {
	__ractx.v3 = __ractx.v1.Write(context.Background(), "a/b/c.txt", "x", "")
}
func (__ractx *_rab43b5118Ctx) _rab43b5118Step6() {
	__ractx.v0.Fatalf("write: %v", __ractx.v3.Err)
}
func (__ractx *_rab43b5118Ctx) _rab43b5118Then5() {
	__ractx._rab43b5118Step6()
}
