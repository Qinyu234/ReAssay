package modelserver_test

import "net/http"

func (__ractx *_rafd8982bfCtx) _rafd8982bfCond21() bool {
	return __ractx.v11.StatusCode != http.StatusBadGateway
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIfInit22() {
	__ractx.v11, __ractx.v12 = post(__ractx.v0, __ractx.v3, __ractx.v1.Token(), __ractx.v10)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep24() {
	__ractx.v0.Fatalf("bad vendor: status code %d, want 502: %s", __ractx.v11.StatusCode, __ractx.v12)
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfThen23() {
	__ractx._rafd8982bfStep24()
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIf20() {
	__ractx._rafd8982bfIfInit22()
	if __ractx._rafd8982bfCond21() {
		__ractx._rafd8982bfThen23()
	}
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfCond26() bool {
	return __ractx.v2.Hits() != 0
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfStep28() {
	__ractx.v0.Fatalf("rejected requests should not reach the vendor: hits=%d", __ractx.v2.Hits())
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfThen27() {
	__ractx._rafd8982bfStep28()
}
func (__ractx *_rafd8982bfCtx) _rafd8982bfIf25() {
	if __ractx._rafd8982bfCond26() {
		__ractx._rafd8982bfThen27()
	}
}
func (__ractx *_rafd8982bfCtx) execute() {
	__ractx._rafd8982bfStep1()
	__ractx._rafd8982bfStep2()
	__ractx._rafd8982bfIf3()
	__ractx._rafd8982bfIf8()
	__ractx._rafd8982bfStep13()
	__ractx._rafd8982bfIf14()
	__ractx._rafd8982bfStep19()
	__ractx._rafd8982bfIf20()
	__ractx._rafd8982bfIf25()
}

var _rafd8982bfReturn = &struct{}{}

type _rafd8982bfLoop struct {
	id        int
	breakLoop bool
}

func _rafd8982bfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafd8982bfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafd8982bfReturn {
		panic(value)
	}
}
func _rafd8982bfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafd8982bfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafd8982bfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafd8982bfLoop)
	if !_rafd8982bfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafd8982bfLoopMatches(signal _rafd8982bfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
