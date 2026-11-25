package filesystem

import (
	"context"
	"reassay/codemode"
	"reassay/world"
	"testing"
)

func TestRunProgramBindsPrincipalAndProvenance(t *testing.T) {
	__ractx := &_raa4e7c84cCtx{v0: t}
	defer func() {
		value := recover()
		_raa4e7c84cRecoverReturn(value)
	}()
	defer func() {
		_raa4e7c84cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa4e7c84cCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     *codemode.Program
	v4     error
	v5     Reply
	v6     Provenance
	v7     world.Record
	v8     bool
	v9     error
	defers []func()
	t11    []Provenance
}

func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
	__ractx.v3, __ractx.v4 = codemode.Compile("alice", "echo hi > a.txt && cat a.txt")
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep5() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen4() {
	__ractx._raa4e7c84cStep5()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf2() {
	if __ractx._raa4e7c84cCond3() {
		__ractx._raa4e7c84cThen4()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep6() {
	__ractx.v5 = __ractx.v1.RunProgram(context.Background(), __ractx.v3, "call-1")
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond8() bool {
	return __ractx.v5.Err != nil
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep10() {
	__ractx.v0.Fatal(__ractx.v5.Err)
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen9() {
	__ractx._raa4e7c84cStep10()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf7() {
	if __ractx._raa4e7c84cCond8() {
		__ractx._raa4e7c84cThen9()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond12() bool {
	return len(__ractx.v5.Provenance) != 2
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep14() {
	__ractx.v0.Fatalf("provenance = %d", len(__ractx.v5.Provenance))
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen13() {
	__ractx._raa4e7c84cStep14()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf11() {
	if __ractx._raa4e7c84cCond12() {
		__ractx._raa4e7c84cThen13()
	}
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cRangeValue16() {
	__ractx.t11 = __ractx.v5.Provenance
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond19() bool {
	return __ractx.v6.UserID != "alice"
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep21() {
	__ractx.v0.Fatalf("proof user_id = %q", __ractx.v6.UserID)
}
