package main

import "strings"

func (__ractx *_rae742950bCtx) _rae742950bThen38() {
	__ractx._rae742950bStep39()
	panic(_rae742950bLoop{id: 1, breakLoop: false})
}
func (__ractx *_rae742950bCtx) _rae742950bIf36() {
	if __ractx._rae742950bCond37() {
		__ractx._rae742950bThen38()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bCond41() bool {
	return !strings.Contains(__ractx.v7.Error(), __ractx.v6.want)
}
func (__ractx *_rae742950bCtx) _rae742950bStep43() {
	__ractx.v0.Errorf("resolveMount(%q, %q) error = %v, want it to mention %q",
		__ractx.v6.owner, __ractx.v6.project, __ractx.v7, __ractx.v6.want)
}
func (__ractx *_rae742950bCtx) _rae742950bThen42() {
	__ractx._rae742950bStep43()
}
func (__ractx *_rae742950bCtx) _rae742950bIf40() {
	if __ractx._rae742950bCond41() {
		__ractx._rae742950bThen42()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bLoop27() {
	__ractx._rae742950bStep28()
	__ractx._rae742950bIf29()
	__ractx._rae742950bIf36()
	__ractx._rae742950bIf40()
}
func (__ractx *_rae742950bCtx) _rae742950bRange25() {
	__ractx._rae742950bRangeValue26()
	for _, __ractx.v6 = range __ractx.t9 {
		if _rae742950bRunLoop(1, func() {
			__ractx._rae742950bLoop27()
		}) {
			return
		}
	}
}
func (__ractx *_rae742950bCtx) execute() {
	__ractx._rae742950bStep1()
	__ractx._rae742950bIf2()
	__ractx._rae742950bIf6()
	__ractx._rae742950bStep10()
	__ractx._rae742950bIf11()
	__ractx._rae742950bIf15()
	__ractx._rae742950bStep19()
	__ractx._rae742950bIf20()
	__ractx._rae742950bStep24()
	__ractx._rae742950bRange25()
}

var _rae742950bReturn = &struct{}{}

type _rae742950bLoop struct {
	id        int
	breakLoop bool
}

func _rae742950bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae742950bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae742950bReturn {
		panic(value)
	}
}
func _rae742950bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae742950bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae742950bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae742950bLoop)
	if !_rae742950bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae742950bLoopMatches(signal _rae742950bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
