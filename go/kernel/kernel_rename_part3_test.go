package kernel

import "reassay/world"

func (__ractx *_rab144687eCtx) _rab144687eCond41() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rab144687eCtx) _rab144687eIfInit42() {
	_, __ractx.v10 = __ractx.v1.Apply(Meta{Actor: ActorHuman}, []world.Op{__ractx.v9.Inverse})
}
func (__ractx *_rab144687eCtx) _rab144687eStep44() {
	__ractx.v0.Fatalf("apply inverse: %v", __ractx.v10)
}
func (__ractx *_rab144687eCtx) _rab144687eThen43() {
	__ractx._rab144687eStep44()
}
func (__ractx *_rab144687eCtx) _rab144687eIf40() {
	__ractx._rab144687eIfInit42()
	if __ractx._rab144687eCond41() {
		__ractx._rab144687eThen43()
	}
}
func (__ractx *_rab144687eCtx) _rab144687eCond46() bool {
	return __ractx.v11 != "hello"
}
func (__ractx *_rab144687eCtx) _rab144687eIfInit47() {
	__ractx.v11 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
func (__ractx *_rab144687eCtx) _rab144687eStep49() {
	__ractx.v0.Fatalf("content after inverse restore = %q", __ractx.v11)
}
func (__ractx *_rab144687eCtx) _rab144687eThen48() {
	__ractx._rab144687eStep49()
}
func (__ractx *_rab144687eCtx) _rab144687eIf45() {
	__ractx._rab144687eIfInit47()
	if __ractx._rab144687eCond46() {
		__ractx._rab144687eThen48()
	}
}
func (__ractx *_rab144687eCtx) execute() {
	__ractx._rab144687eStep1()
	__ractx._rab144687eIf2()
	__ractx._rab144687eStep7()
	__ractx._rab144687eIf8()
	__ractx._rab144687eIf12()
	__ractx._rab144687eIf16()
	__ractx._rab144687eIf21()
	__ractx._rab144687eStep26()
	__ractx._rab144687eIf27()
	__ractx._rab144687eStep31()
	__ractx._rab144687eIf32()
	__ractx._rab144687eIf36()
	__ractx._rab144687eIf40()
	__ractx._rab144687eIf45()
}

var _rab144687eReturn = &struct{}{}

type _rab144687eLoop struct {
	id        int
	breakLoop bool
}

func _rab144687eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab144687eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab144687eReturn {
		panic(value)
	}
}
func _rab144687eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab144687eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab144687eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab144687eLoop)
	if !_rab144687eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
