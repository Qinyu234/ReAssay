package store

func (__ractx *_ra492ec60dCtx) _ra492ec60dIf12() {
	__ractx._ra492ec60dIfInit14()
	if __ractx._ra492ec60dCond13() {
		__ractx._ra492ec60dThen15()
	}
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dCond18() bool {
	return __ractx.v6 != __ractx.v1
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIfInit19() {
	__ractx.v6 = Root(__ractx.v2)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dStep21() {
	__ractx.v0.Fatalf("should find the root containing .env at %q, got %q", __ractx.v1, __ractx.v6)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dThen20() {
	__ractx._ra492ec60dStep21()
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIf17() {
	__ractx._ra492ec60dIfInit19()
	if __ractx._ra492ec60dCond18() {
		__ractx._ra492ec60dThen20()
	}
}
func (__ractx *_ra492ec60dCtx) execute() {
	__ractx._ra492ec60dStep1()
	__ractx._ra492ec60dIf2()
	__ractx._ra492ec60dIf7()
	__ractx._ra492ec60dIf12()
	__ractx._ra492ec60dIf17()
}

var _ra492ec60dReturn = &struct{}{}

type _ra492ec60dLoop struct {
	id        int
	breakLoop bool
}

func _ra492ec60dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra492ec60dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra492ec60dReturn {
		panic(value)
	}
}
func _ra492ec60dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra492ec60dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra492ec60dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra492ec60dLoop)
	if !_ra492ec60dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra492ec60dLoopMatches(signal _ra492ec60dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra492ec60dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra492ec60dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
