package main

import (
	"reassay/agent"
	"reassay/filesystem"
	"time"
)

func (__ractx *_rac4621a8eCtx) _rac4621a8eIf1() {
	__ractx._rac4621a8eIfInit3()
	if __ractx._rac4621a8eCond2() {
		__ractx._rac4621a8eThen4()
	}
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eStep6() {
	__ractx.v3 = atomNote(agent.Result{ExitCode: 0, Wall: time.Second, Atoms: []filesystem.Atom{{Stage: 1}}})
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eCond8() bool {
	return __ractx.v3 != __ractx.v4
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eIfInit9() {
	__ractx.v4 = "exit 0 · 1s"
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eStep11() {
	__ractx.v0.Fatalf("single-segment atomNote = %q, want %q", __ractx.v3, __ractx.v4)
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eThen10() {
	__ractx._rac4621a8eStep11()
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eIf7() {
	__ractx._rac4621a8eIfInit9()
	if __ractx._rac4621a8eCond8() {
		__ractx._rac4621a8eThen10()
	}
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eStep12() {
	__ractx.v5 = atomNote(agent.Result{ExitCode: 1,
		Wall: 1500 * time.Millisecond, Atoms: []filesystem.Atom{{Stage: 1},
			{Stage: 2}, {Stage: 3}}, Seq: 7, Cwd: "app", Truncated: true, FullPath: "/tmp/full.txt"})
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eStep13() {
	__ractx.v6 = "exit 1 · 1.5s · 3 segments · chain #7 · in app · output trun" + "cated, full text /tmp/full.txt"
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eCond15() bool {
	return __ractx.v5 != __ractx.v6
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eStep17() {
	__ractx.v0.Fatalf("multi-segment atomNote = %q, want %q", __ractx.v5, __ractx.v6)
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eThen16() {
	__ractx._rac4621a8eStep17()
}
func (__ractx *_rac4621a8eCtx) _rac4621a8eIf14() {
	if __ractx._rac4621a8eCond15() {
		__ractx._rac4621a8eThen16()
	}
}
func (__ractx *_rac4621a8eCtx) execute() {
	__ractx._rac4621a8eIf1()
	__ractx._rac4621a8eStep6()
	__ractx._rac4621a8eIf7()
	__ractx._rac4621a8eStep12()
	__ractx._rac4621a8eStep13()
	__ractx._rac4621a8eIf14()
}

var _rac4621a8eReturn = &struct{}{}

type _rac4621a8eLoop struct {
	id        int
	breakLoop bool
}

func _rac4621a8eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac4621a8eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac4621a8eReturn {
		panic(value)
	}
}
func _rac4621a8eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac4621a8eRecoverLoop(id, recover())
	}()
	fn()
	return
}
