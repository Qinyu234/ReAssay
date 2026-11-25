package bash

import osexec "os/exec"

func (__ractx *_rac336f5deCtx) _rac336f5deIfInit6() {
	_, __ractx.v1 = osexec.LookPath("cmd")
}
func (__ractx *_rac336f5deCtx) _rac336f5deThen7() {
	{
		__ractx.t0 = []string{"cmd", "/c", "cd"}
		panic(_rac336f5deReturn)
	}
}
func (__ractx *_rac336f5deCtx) _rac336f5deIf4() {
	__ractx._rac336f5deIfInit6()
	if __ractx._rac336f5deCond5() {
		__ractx._rac336f5deThen7()
	}
}
func (__ractx *_rac336f5deCtx) _rac336f5deThen3() {
	__ractx._rac336f5deIf4()
	{
		__ractx.t0 = nil
		panic(_rac336f5deReturn)
	}
}
func (__ractx *_rac336f5deCtx) _rac336f5deIf1() {
	if __ractx._rac336f5deCond2() {
		__ractx._rac336f5deThen3()
	}
}
func (__ractx *_rac336f5deCtx) _rac336f5deCond9() bool {
	return __ractx.v2 == nil
}
func (__ractx *_rac336f5deCtx) _rac336f5deIfInit10() {
	_, __ractx.v2 = osexec.LookPath("pwd")
}
func (__ractx *_rac336f5deCtx) _rac336f5deThen11() {
	{
		__ractx.t0 = []string{"pwd"}
		panic(_rac336f5deReturn)
	}
}
func (__ractx *_rac336f5deCtx) _rac336f5deIf8() {
	__ractx._rac336f5deIfInit10()
	if __ractx._rac336f5deCond9() {
		__ractx._rac336f5deThen11()
	}
}
func (__ractx *_rac336f5deCtx) execute() {
	__ractx._rac336f5deIf1()
	__ractx._rac336f5deIf8()
	{
		__ractx.t0 = nil
		panic(_rac336f5deReturn)
	}
}

var _rac336f5deReturn = &struct{}{}

type _rac336f5deLoop struct {
	id        int
	breakLoop bool
}

func _rac336f5deRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac336f5deRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac336f5deReturn {
		panic(value)
	}
}
func _rac336f5deRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac336f5deRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac336f5deRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac336f5deLoop)
	if !_rac336f5deLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac336f5deLoopMatches(signal _rac336f5deLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
