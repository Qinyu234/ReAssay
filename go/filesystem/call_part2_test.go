package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

type _ra5e781960Loop struct {
	id        int
	breakLoop bool
}

func _ra5e781960RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5e781960RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5e781960Return {
		panic(value)
	}
}
func _ra5e781960RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5e781960RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5e781960RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5e781960Loop)
	if !_ra5e781960LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5e781960LoopMatches(signal _ra5e781960Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5e781960All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5e781960Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteRecordsCallID(t *testing.T) {
	__ractx := &_ra55468e04Ctx{v0: t}
	defer func() {
		value := recover()
		_ra55468e04RecoverReturn(value)
	}()
	defer func() {
		_ra55468e04RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra55468e04Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     world.Record
	v5     bool
	v6     error
	defers []func()
}

func (__ractx *_ra55468e04Ctx) _ra55468e04Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Cond3() bool {
	return __ractx.v3.Err != nil
}
func (__ractx *_ra55468e04Ctx) _ra55468e04IfInit4() {
	__ractx.v3 = __ractx.v1.Write(context.Background(), "a.txt", "hello", "c2")
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Step6() {
	__ractx.v0.Fatalf("write: %v", __ractx.v3.Err)
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Then5() {
	__ractx._ra55468e04Step6()
}
