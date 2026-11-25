package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra495ccb5fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra495ccb5fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMvRefusesExistingTarget(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	if reply := manager.Run(context.Background(), "mv a.txt b.txt", ""); reply.Err == nil {
		t.Fatal("mv onto an existing target succeeded")
	}
}
func TestRmMakesFileInvisible(t *testing.T) {
	__ractx := &_ra57dfa605Ctx{v0: t}
	defer func() {
		value := recover()
		_ra57dfa605RecoverReturn(value)
	}()
	defer func() {
		_ra57dfa605RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra57dfa605Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     error
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_ra57dfa605Ctx) _ra57dfa605Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "a\n"})
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Step2() {
	runScript(__ractx.v0, __ractx.v1, "rm a.txt")
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Cond4() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605IfInit5() {
	_, __ractx.v4 = __ractx.v2.Read("a.txt")
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Step7() {
	__ractx.v0.Fatal("rm left the file readable")
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Then6() {
	__ractx._ra57dfa605Step7()
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605If3() {
	__ractx._ra57dfa605IfInit5()
	if __ractx._ra57dfa605Cond4() {
		__ractx._ra57dfa605Then6()
	}
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Step8() {
	runScript(__ractx.v0, __ractx.v1, "ls")
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605IfInit11() {
	_, __ractx.v5 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Step13() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v5)
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605Then12() {
	__ractx._ra57dfa605Step13()
}
func (__ractx *_ra57dfa605Ctx) _ra57dfa605If9() {
	__ractx._ra57dfa605IfInit11()
	if __ractx._ra57dfa605Cond10() {
		__ractx._ra57dfa605Then12()
	}
}
