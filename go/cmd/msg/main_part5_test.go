package main

import (
	"reassay/store"
	"testing"
)

func (__ractx *_ra7d92682bCtx) _ra7d92682bRange8() {
	__ractx._ra7d92682bRangeValue9()
	for _, __ractx.v2 = range __ractx.t5 {
		if _ra7d92682bRunLoop(2, func() {
			__ractx._ra7d92682bLoop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra7d92682bCtx) execute() {
	__ractx._ra7d92682bRange1()
	__ractx._ra7d92682bRange8()
}

var _ra7d92682bReturn = &struct{}{}

type _ra7d92682bLoop struct {
	id        int
	breakLoop bool
}

func _ra7d92682bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7d92682bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7d92682bReturn {
		panic(value)
	}
}
func _ra7d92682bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7d92682bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7d92682bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7d92682bLoop)
	if !_ra7d92682bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7d92682bLoopMatches(signal _ra7d92682bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7d92682bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7d92682bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWithTodoInjectsLatestList(t *testing.T) {
	session := &store.Session{Events: []store.Event{{Type: "todo",
		Items: []store.TodoItem{{Content: "old", Status: "done"}}},
		{Type: "todo", Items: []store.TodoItem{{Content: "write main.go",
			Status: "pending"}, {Content: "run tests", Status: "in_progress"}}},
		{Type: "notice", Content: "a side note must not affect the list"}}}
	want := "You are the assistant\n\nCurrent list:\n  ☐ write main.go\n  ▸ run tests\n"
	if got := withTodo("You are the assistant", session); got != want {
		t.Fatalf("System = %q, want %q", got, want)
	}
}
func TestWithTodoLeavesSystemAlone(t *testing.T) {
	session := &store.Session{Events: []store.Event{{Type: "message", Role: "user", Content: "question"}}}
	if got := withTodo("You are the assistant", session); got != "You are the assistant" {
		t.Fatalf("System = %q", got)
	}
	if got := withTodo("", session); got != "" {
		t.Fatalf("System = %q", got)
	}
}
