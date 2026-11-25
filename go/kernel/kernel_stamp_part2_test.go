package kernel

import "reassay/hlc"

func (__ractx *_radb5f250cCtx) _radb5f250cThen19() {
	__ractx._radb5f250cStep20()
}
func (__ractx *_radb5f250cCtx) _radb5f250cIf17() {
	if __ractx._radb5f250cCond18() {
		__ractx._radb5f250cThen19()
	}
}
func (__ractx *_radb5f250cCtx) _radb5f250cCond22() bool {
	return hlc.Compare(__ractx.v5, __ractx.v6) >= 0
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep24() {
	__ractx.v0.Fatalf("the second stamp is not greater: %s >= %s", __ractx.v5, __ractx.v6)
}
func (__ractx *_radb5f250cCtx) _radb5f250cThen23() {
	__ractx._radb5f250cStep24()
}
func (__ractx *_radb5f250cCtx) _radb5f250cIf21() {
	if __ractx._radb5f250cCond22() {
		__ractx._radb5f250cThen23()
	}
}
func (__ractx *_radb5f250cCtx) execute() {
	__ractx._radb5f250cStep1()
	__ractx._radb5f250cIf2()
	__ractx._radb5f250cStep6()
	__ractx._radb5f250cIf7()
	__ractx._radb5f250cStep11()
	__ractx._radb5f250cIf12()
	__ractx._radb5f250cStep16()
	__ractx._radb5f250cIf17()
	__ractx._radb5f250cIf21()
}

var _radb5f250cReturn = &struct{}{}

type _radb5f250cLoop struct {
	id        int
	breakLoop bool
}

func _radb5f250cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radb5f250cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radb5f250cReturn {
		panic(value)
	}
}
func _radb5f250cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radb5f250cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radb5f250cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radb5f250cLoop)
	if !_radb5f250cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radb5f250cLoopMatches(signal _radb5f250cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radb5f250cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radb5f250cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
