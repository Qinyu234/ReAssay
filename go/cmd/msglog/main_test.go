package main

import (
	"reassay/store"
	"testing"
)

func TestAsideTodo(t *testing.T) {
	ev := store.Event{Type: "todo", Dir: "in",
		Items: []store.TodoItem{{Content: "write main.go", Status: "pending"}, {Content: "run tests", Status: "in_progress"}}}
	got, ok := aside(ev, "←")
	if !ok {
		t.Fatal("todo should be treated as an aside")
	}
	want := "← todo:\n    ☐ write main.go\n    ▸ run tests\n"
	if got != want {
		t.Fatalf("aside(todo) = %q, want %q", got, want)
	}
}
func TestAsideNotice(t *testing.T) {
	__ractx := &_raafddb744Ctx{v0: t}
	defer func() {
		value := recover()
		_raafddb744RecoverReturn(value)
	}()
	defer func() {
		_raafddb744RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raafddb744Ctx struct {
	v0     *testing.T
	v1     store.Event
	v2     string
	v3     bool
	v4     string
	v5     bool
	defers []func()
}

func (__ractx *_raafddb744Ctx) _raafddb744Step1() {
	__ractx.v1 = store.Event{Type: "notice", Dir: "out",
		Content: "the world was rolled back after this session (chain tail #5 " +
			"is an undo); do not assume the previous change is still ther" + "e."}
	__ractx.v2, __ractx.v3 = aside(__ractx.v1, "→")
}
func (__ractx *_raafddb744Ctx) _raafddb744Cond3() bool {
	return !__ractx.v3
}
func (__ractx *_raafddb744Ctx) _raafddb744Step5() {
	__ractx.v0.Fatal("notice should be treated as an aside")
}
func (__ractx *_raafddb744Ctx) _raafddb744Then4() {
	__ractx._raafddb744Step5()
}
func (__ractx *_raafddb744Ctx) _raafddb744If2() {
	if __ractx._raafddb744Cond3() {
		__ractx._raafddb744Then4()
	}
}
func (__ractx *_raafddb744Ctx) _raafddb744Step6() {
	__ractx.v4 = "→ notice: the world was rolled back after this session (chai" +
		"n tail #5 is an undo); do not assume the previous change is " + "still there.\n"
}
func (__ractx *_raafddb744Ctx) _raafddb744Cond8() bool {
	return __ractx.v2 != __ractx.v4
}
func (__ractx *_raafddb744Ctx) _raafddb744Step10() {
	__ractx.v0.Fatalf("aside(notice) = %q, want %q", __ractx.v2, __ractx.v4)
}
func (__ractx *_raafddb744Ctx) _raafddb744Then9() {
	__ractx._raafddb744Step10()
}
func (__ractx *_raafddb744Ctx) _raafddb744If7() {
	if __ractx._raafddb744Cond8() {
		__ractx._raafddb744Then9()
	}
}
func (__ractx *_raafddb744Ctx) _raafddb744Cond12() bool {
	return __ractx.v5
}
func (__ractx *_raafddb744Ctx) _raafddb744IfInit13() {
	_, __ractx.v5 = aside(store.Event{Type: "message", Role: "user", Content: "question"}, "→")
}
func (__ractx *_raafddb744Ctx) _raafddb744Step15() {
	__ractx.v0.Fatal("an ordinary message must not be treated as an aside")
}
func (__ractx *_raafddb744Ctx) _raafddb744Then14() {
	__ractx._raafddb744Step15()
}
func (__ractx *_raafddb744Ctx) _raafddb744If11() {
	__ractx._raafddb744IfInit13()
	if __ractx._raafddb744Cond12() {
		__ractx._raafddb744Then14()
	}
}
