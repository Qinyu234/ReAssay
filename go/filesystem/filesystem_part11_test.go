package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _rafa72566dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafa72566dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSemicolonAlwaysContinues(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	manager.Run(context.Background(), "cat missing.txt ; echo reached > out.txt", "")
	if exists, _ := w.ExistsFile("out.txt"); !exists {
		t.Fatal("; stopped after a failure")
	}
}
func TestAtomsShareGroupAndStage(t *testing.T) {
	__ractx := &_rac21e4f84Ctx{v0: t}
	defer func() {
		value := recover()
		_rac21e4f84RecoverReturn(value)
	}()
	defer func() {
		_rac21e4f84RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac21e4f84Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     []world.Record
	v5     error
	v6     int
	v7     world.Record
	defers []func()
	t9     []world.Record
}

func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step2() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "echo a > a.txt && echo b > b.txt")
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Cond4() bool {
	return __ractx.v3.Group == ""
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step6() {
	__ractx.v0.Fatal("no group")
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Then5() {
	__ractx._rac21e4f84Step6()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84If3() {
	if __ractx._rac21e4f84Cond4() {
		__ractx._rac21e4f84Then5()
	}
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step7() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Records()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Then10() {
	__ractx._rac21e4f84Step11()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84If8() {
	if __ractx._rac21e4f84Cond9() {
		__ractx._rac21e4f84Then10()
	}
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Cond13() bool {
	return len(__ractx.v4) != 2
}
