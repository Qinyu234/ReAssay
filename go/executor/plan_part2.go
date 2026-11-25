package executor

import "fmt"

func (__ractx *_racede043fCtx) _racede043fCaseBody10() {
	__ractx._racede043fStep11()
	__ractx._racede043fIf12()
	{
		__ractx.t3 = __ractx.v4
		panic(_racede043fReturn)
	}
}
func (__ractx *_racede043fCtx) _racede043fSwitchDefault16() {
	{
		__ractx.t3 = denyOperation(__ractx.v4, fmt.Sprintf("unknown tool: %s", __ractx.v2.Name))
		panic(_racede043fReturn)
	}
}
func (__ractx *_racede043fCtx) _racede043fCase17() {
	if __ractx._racede043fCase9() {
		__ractx._racede043fCaseBody10()
		return
	} else {
		__ractx._racede043fSwitchDefault16()
	}
}
func (__ractx *_racede043fCtx) _racede043fCase18() {
	if __ractx._racede043fCase7() {
		__ractx._racede043fCaseBody8()
		return
	} else {
		__ractx._racede043fCase17()
	}
}
func (__ractx *_racede043fCtx) _racede043fCase19() {
	if __ractx._racede043fCase5() {
		__ractx._racede043fCaseBody6()
		return
	} else {
		__ractx._racede043fCase18()
	}
}
func (__ractx *_racede043fCtx) _racede043fCase20() {
	if __ractx._racede043fCase3() {
		__ractx._racede043fCaseBody4()
		return
	} else {
		__ractx._racede043fCase19()
	}
}
func (__ractx *_racede043fCtx) _racede043fSwitch2() {
	__ractx.t8 = __ractx.v2.Name
	__ractx._racede043fCase20()
}
func (__ractx *_racede043fCtx) execute() {
	__ractx._racede043fStep1()
	__ractx._racede043fSwitch2()
}

var _racede043fReturn = &struct{}{}

type _racede043fLoop struct {
	id        int
	breakLoop bool
}

func _racede043fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racede043fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racede043fReturn {
		panic(value)
	}
}
func _racede043fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racede043fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racede043fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racede043fLoop)
	if !_racede043fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racede043fLoopMatches(signal _racede043fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
