package executor

import "strings"

func (__ractx *_ra53bb8cdCtx) _ra53bb8cdIf15() {
	if __ractx._ra53bb8cdCond16() {
		__ractx._ra53bb8cdThen17()
	}
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep19() {
	__ractx.v6 = &Executor{}
	__ractx.v5, __ractx.v2 = __ractx.v6.plan(__ractx.v1, "s1", __ractx.v3)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdCond21() bool {
	return __ractx.v2 == nil || !__ractx.v5.Denied
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep23() {
	__ractx.v0.Fatalf("the default should deny irreversible operations: op=%+v err=%v", __ractx.v5, __ractx.v2)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdThen22() {
	__ractx._ra53bb8cdStep23()
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdIf20() {
	if __ractx._ra53bb8cdCond21() {
		__ractx._ra53bb8cdThen22()
	}
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdCond25() bool {
	return !strings.Contains(__ractx.v5.Reason, "checkpoint")
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdStep27() {
	__ractx.v0.Fatalf("denial reason does not mention a checkpoint: %q", __ractx.v5.Reason)
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdThen26() {
	__ractx._ra53bb8cdStep27()
}
func (__ractx *_ra53bb8cdCtx) _ra53bb8cdIf24() {
	if __ractx._ra53bb8cdCond25() {
		__ractx._ra53bb8cdThen26()
	}
}
func (__ractx *_ra53bb8cdCtx) execute() {
	__ractx._ra53bb8cdStep1()
	__ractx._ra53bb8cdIf2()
	__ractx._ra53bb8cdStep6()
	__ractx._ra53bb8cdIf7()
	__ractx._ra53bb8cdIf11()
	__ractx._ra53bb8cdIf15()
	__ractx._ra53bb8cdStep19()
	__ractx._ra53bb8cdIf20()
	__ractx._ra53bb8cdIf24()
}

var _ra53bb8cdReturn = &struct{}{}

type _ra53bb8cdLoop struct {
	id        int
	breakLoop bool
}

func _ra53bb8cdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra53bb8cdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra53bb8cdReturn {
		panic(value)
	}
}
func _ra53bb8cdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra53bb8cdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra53bb8cdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra53bb8cdLoop)
	if !_ra53bb8cdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra53bb8cdLoopMatches(signal _ra53bb8cdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
