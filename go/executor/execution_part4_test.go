package executor

func (__ractx *_ra568e53fbCtx) _ra568e53fbStep65() {
	__ractx.v0.Fatalf("World root = %q, want %q", __ractx.v3.World().Root(), __ractx.v1)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen64() {
	__ractx._ra568e53fbStep65()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf62() {
	if __ractx._ra568e53fbCond63() {
		__ractx._ra568e53fbThen64()
	}
}
func (__ractx *_ra568e53fbCtx) execute() {
	__ractx._ra568e53fbStep1()
	__ractx._ra568e53fbIf2()
	__ractx._ra568e53fbStep7()
	__ractx._ra568e53fbIf8()
	__ractx._ra568e53fbStep12()
	__ractx._ra568e53fbIf13()
	__ractx._ra568e53fbStep17()
	__ractx._ra568e53fbIf18()
	__ractx._ra568e53fbIf22()
	__ractx._ra568e53fbIf26()
	__ractx._ra568e53fbStep30()
	__ractx._ra568e53fbIf31()
	__ractx._ra568e53fbIf35()
	__ractx._ra568e53fbStep39()
	__ractx._ra568e53fbIf40()
	__ractx._ra568e53fbIf44()
	__ractx._ra568e53fbIf48()
	__ractx._ra568e53fbStep52()
	__ractx._ra568e53fbIf53()
	__ractx._ra568e53fbStep57()
	__ractx._ra568e53fbIf58()
	__ractx._ra568e53fbIf62()
}

var _ra568e53fbReturn = &struct{}{}

type _ra568e53fbLoop struct {
	id        int
	breakLoop bool
}

func _ra568e53fbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra568e53fbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra568e53fbReturn {
		panic(value)
	}
}
func _ra568e53fbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra568e53fbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra568e53fbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra568e53fbLoop)
	if !_ra568e53fbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra568e53fbLoopMatches(signal _ra568e53fbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra568e53fbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra568e53fbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
