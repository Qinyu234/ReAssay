package main

import (
	"reassay/agent"
	"reassay/world"
	"testing"
)

func _ra3415f256RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3415f256Loop)
	if !_ra3415f256LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3415f256LoopMatches(signal _ra3415f256Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3415f256All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3415f256Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRollbackNotice(t *testing.T) {
	cases := []struct {
		name   string
		tail   world.Record
		ok     bool
		lastFs int64
		want   string
	}{{name: "undo after the session", tail: world.Record{Seq: 5,
		Kind: world.KindUndo}, ok: true, lastFs: 3,
		want: "the world was rolled back after this session (chain tail #5 " +
			"is an undo); do not assume the previous change is still ther" + "e."},
		{name: "undo before the session", tail: world.Record{Seq: 3,
			Kind: world.KindUndo}, ok: true, lastFs: 5, want: ""},
		{name: "chain tail is an ordinary write", tail: world.Record{Seq: 9},
			ok: true, lastFs: 3, want: ""}, {name: "empty chain", ok: false, lastFs: 0, want: ""}}
	for _, c := range cases {
		if got := rollbackNotice(c.tail, c.ok, c.lastFs); got != c.want {
			t.Errorf("%s: rollbackNotice = %q, want %q", c.name, got, c.want)
		}
	}
}
func TestAtomNote(t *testing.T) {
	__ractx := &_rac4621a8eCtx{v0: t}
	defer func() {
		value := recover()
		_rac4621a8eRecoverReturn(value)
	}()
	defer func() {
		_rac4621a8eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac4621a8eCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     string
	v4     string
	v5     string
	v6     string
	defers []func()
}

func (__ractx *_rac4621a8eCtx) _rac4621a8eCond2() bool {
	return __ractx.v1 != __ractx.v2
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eIfInit3() {
	__ractx.v1, __ractx.v2 = atomNote(agent.Result{ExitCode: 0}), "exit 0 · 0s"
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eStep5() {
	__ractx.v0.Fatalf("read-only call atomNote = %q, want %q", __ractx.v1, __ractx.v2)
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eThen4() {
	__ractx._rac4621a8eStep5()
}
