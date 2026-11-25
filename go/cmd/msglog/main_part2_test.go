package main

import (
	"bytes"
	"reassay/store"
	"testing"
)

func (__ractx *_raafddb744Ctx) execute() {
	__ractx._raafddb744Step1()
	__ractx._raafddb744If2()
	__ractx._raafddb744Step6()
	__ractx._raafddb744If7()
	__ractx._raafddb744If11()
}

var _raafddb744Return = &struct{}{}

type _raafddb744Loop struct {
	id        int
	breakLoop bool
}

func _raafddb744RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raafddb744RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raafddb744Return {
		panic(value)
	}
}
func _raafddb744RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raafddb744RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raafddb744RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raafddb744Loop)
	if !_raafddb744LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raafddb744LoopMatches(signal _raafddb744Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raafddb744All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raafddb744Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestWriteJSONL(t *testing.T) {
	__ractx := &_rac2ab4a02Ctx{v0: t}
	defer func() {
		value := recover()
		_rac2ab4a02RecoverReturn(value)
	}()
	defer func() {
		_rac2ab4a02RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac2ab4a02Ctx struct {
	v0     *testing.T
	v1     *store.Session
	v2     bytes.Buffer
	v3     error
	v4     []string
	v5     store.Header
	v6     error
	v7     store.Event
	v8     error
	defers []func()
}

func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step1() {
	__ractx.v1 = &store.Session{Header: store.Header{Type: "session",
		Version: 1, ID: "s1", Project: "--a--", Cwd: "/a", Provider: "p",
		Model: "m", CreatedAt: 1}, Events: []store.Event{{Seq: 0,
		Type: "message", Time: 2, Dir: "out", Role: "user",
		Content: "question"}, {Seq: 1, Type: "todo", Time: 3, Dir: "in",
		Items: []store.TodoItem{{Content: "write", Status: "pending"}}}}}
}
