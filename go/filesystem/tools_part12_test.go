package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _raddc89e1fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raddc89e1fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raddc89e1fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raddc89e1fLoop)
	if !_raddc89e1fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raddc89e1fLoopMatches(signal _raddc89e1fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raddc89e1fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raddc89e1fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEditRefusesEmptyOld(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "abc"})
	reply := manager.Edit(context.Background(), "a.txt", "", "x", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old is empty" {
		t.Fatalf("err = %v", reply.Err)
	}
}
func TestReadNumbersLinesAndDoesNotRecord(t *testing.T) {
	__ractx := &_race9fa744Ctx{v0: t}
	defer func() {
		value := recover()
		_race9fa744RecoverReturn(value)
	}()
	defer func() {
		_race9fa744RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _race9fa744Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     []world.Record
	defers []func()
}

func (__ractx *_race9fa744Ctx) _race9fa744Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, map[string]string{"a.txt": "one\ntwo\n"})
}
func (__ractx *_race9fa744Ctx) _race9fa744Step2() {
	__ractx.v3 = __ractx.v1.Read("a.txt", 0, 0)
}
func (__ractx *_race9fa744Ctx) _race9fa744Cond4() bool {
	return __ractx.v3.Err != nil
}
func (__ractx *_race9fa744Ctx) _race9fa744Step6() {
	__ractx.v0.Fatalf("read: %v", __ractx.v3.Err)
}
func (__ractx *_race9fa744Ctx) _race9fa744Then5() {
	__ractx._race9fa744Step6()
}
func (__ractx *_race9fa744Ctx) _race9fa744If3() {
	if __ractx._race9fa744Cond4() {
		__ractx._race9fa744Then5()
	}
}
func (__ractx *_race9fa744Ctx) _race9fa744Cond8() bool {
	return __ractx.v3.Output != "1\tone\n2\ttwo\n"
}
func (__ractx *_race9fa744Ctx) _race9fa744Step10() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3.Output)
}
