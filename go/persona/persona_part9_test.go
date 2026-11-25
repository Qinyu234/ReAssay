package persona

func (__ractx *_ra4e2730ecCtx) _ra4e2730ecCond19() bool {
	return __ractx.v5.Revision != 2
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep21() {
	__ractx.v0.Fatalf("revision after update = %d", __ractx.v5.Revision)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecThen20() {
	__ractx._ra4e2730ecStep21()
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecIf18() {
	if __ractx._ra4e2730ecCond19() {
		__ractx._ra4e2730ecThen20()
	}
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep22() {
	__ractx.v6, __ractx.v4 = __ractx.v1.Persona("custom", 1)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecCond24() bool {
	return __ractx.v4 != nil || __ractx.v6.Prompt != "Confirm the facts first."
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep26() {
	__ractx.v0.Fatalf("old persona revision = %+v, %v", __ractx.v6, __ractx.v4)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecThen25() {
	__ractx._ra4e2730ecStep26()
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecIf23() {
	if __ractx._ra4e2730ecCond24() {
		__ractx._ra4e2730ecThen25()
	}
}
func (__ractx *_ra4e2730ecCtx) execute() {
	__ractx._ra4e2730ecStep1()
	__ractx._ra4e2730ecStep2()
	__ractx._ra4e2730ecStep3()
	__ractx._ra4e2730ecIf4()
	__ractx._ra4e2730ecIf8()
	__ractx._ra4e2730ecStep12()
	__ractx._ra4e2730ecStep13()
	__ractx._ra4e2730ecIf14()
	__ractx._ra4e2730ecIf18()
	__ractx._ra4e2730ecStep22()
	__ractx._ra4e2730ecIf23()
}

var _ra4e2730ecReturn = &struct{}{}

type _ra4e2730ecLoop struct {
	id        int
	breakLoop bool
}

func _ra4e2730ecRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4e2730ecRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4e2730ecReturn {
		panic(value)
	}
}
func _ra4e2730ecRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4e2730ecRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4e2730ecRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4e2730ecLoop)
	if !_ra4e2730ecLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4e2730ecLoopMatches(signal _ra4e2730ecLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
