package world

func (__ractx *_raeaf5b98aCtx) _raeaf5b98aCond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aThen20() {
	__ractx._raeaf5b98aStep21()
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIf18() {
	if __ractx._raeaf5b98aCond19() {
		__ractx._raeaf5b98aThen20()
	}
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aCond23() bool {
	return string(__ractx.v5) != "abc"
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep25() {
	__ractx.v0.Fatalf("file changed after the rejection: %q", __ractx.v5)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aThen24() {
	__ractx._raeaf5b98aStep25()
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIf22() {
	if __ractx._raeaf5b98aCond23() {
		__ractx._raeaf5b98aThen24()
	}
}
func (__ractx *_raeaf5b98aCtx) execute() {
	__ractx._raeaf5b98aStep1()
	__ractx._raeaf5b98aIf2()
	__ractx._raeaf5b98aIf7()
	__ractx._raeaf5b98aIf12()
	__ractx._raeaf5b98aStep17()
	__ractx._raeaf5b98aIf18()
	__ractx._raeaf5b98aIf22()
}

var _raeaf5b98aReturn = &struct{}{}

type _raeaf5b98aLoop struct {
	id        int
	breakLoop bool
}

func _raeaf5b98aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raeaf5b98aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raeaf5b98aReturn {
		panic(value)
	}
}
func _raeaf5b98aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raeaf5b98aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raeaf5b98aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raeaf5b98aLoop)
	if !_raeaf5b98aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raeaf5b98aLoopMatches(signal _raeaf5b98aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raeaf5b98aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
