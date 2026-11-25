package modelserver_test

import "reassay/modelserver"

func (__ractx *_raa9c8d32eCtx) _raa9c8d32eCond37() bool {
	return __ractx.v1.last().model != "config-model-v2"
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eStep39() {
	__ractx.v0.Fatalf("vendor received model = %q, want config-model-v2 from the new revision", __ractx.v1.last().model)
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eThen38() {
	__ractx._raa9c8d32eStep39()
}
func (__ractx *_raa9c8d32eCtx) _raa9c8d32eIf36() {
	if __ractx._raa9c8d32eCond37() {
		__ractx._raa9c8d32eThen38()
	}
}
func (__ractx *_raa9c8d32eCtx) execute() {
	__ractx._raa9c8d32eStep1()
	__ractx._raa9c8d32eStep2()
	__ractx._raa9c8d32eStep3()
	__ractx._raa9c8d32eStep4()
	__ractx._raa9c8d32eStep5()
	__ractx._raa9c8d32eIf6()
	__ractx._raa9c8d32eStep10()
	__ractx._raa9c8d32eStep11()
	__ractx._raa9c8d32eIf12()
	__ractx._raa9c8d32eStep16()
	__ractx._raa9c8d32eIf17()
	__ractx._raa9c8d32eStep21()
	__ractx._raa9c8d32eStep22()
	__ractx._raa9c8d32eIf23()
	{
		__ractx.v14 = *new(modelserver.ChatResponse)
	}
	__ractx._raa9c8d32eIf27()
	__ractx._raa9c8d32eIf32()
	__ractx._raa9c8d32eIf36()
}

var _raa9c8d32eReturn = &struct{}{}

type _raa9c8d32eLoop struct {
	id        int
	breakLoop bool
}

func _raa9c8d32eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa9c8d32eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa9c8d32eReturn {
		panic(value)
	}
}
func _raa9c8d32eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa9c8d32eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa9c8d32eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa9c8d32eLoop)
	if !_raa9c8d32eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa9c8d32eLoopMatches(signal _raa9c8d32eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa9c8d32eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa9c8d32eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
