package filesystem

import (
	"context"
	"reassay/bash"
	"reassay/world"
	"testing"
)

func _ra988f4bbfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra988f4bbfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func runScript(t *testing.T, m *Manager, script string) Reply {
	t.Helper()
	reply := m.Run(context.Background(), script, "")
	if reply.Err != nil {
		t.Fatalf("run %q: %v", script, reply.Err)
	}
	return reply
}
func TestNewRejectsMissingOrInvalidMount(t *testing.T) {
	__ractx := &_rae09be054Ctx{v0: t}
	defer func() {
		value := recover()
		_rae09be054RecoverReturn(value)
	}()
	defer func() {
		_rae09be054RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae09be054Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     *world.Chain
	v4     []bash.Mount
	v5     bash.Mount
	v6     *Manager
	v7     error
	v8     string
	defers []func()
	t10    []bash.Mount
	t11    []string
}

func (__ractx *_rae09be054Ctx) _rae09be054Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_rae09be054Ctx) _rae09be054Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rae09be054Ctx) _rae09be054Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rae09be054Ctx) _rae09be054Then4() {
	__ractx._rae09be054Step5()
}
func (__ractx *_rae09be054Ctx) _rae09be054If2() {
	if __ractx._rae09be054Cond3() {
		__ractx._rae09be054Then4()
	}
}
func (__ractx *_rae09be054Ctx) _rae09be054Step6() {
	__ractx.v3, __ractx.v2 = world.OpenChain(__ractx.v1.State())
}
func (__ractx *_rae09be054Ctx) _rae09be054Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rae09be054Ctx) _rae09be054Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rae09be054Ctx) _rae09be054Then9() {
	__ractx._rae09be054Step10()
}
func (__ractx *_rae09be054Ctx) _rae09be054If7() {
	if __ractx._rae09be054Cond8() {
		__ractx._rae09be054Then9()
	}
}
