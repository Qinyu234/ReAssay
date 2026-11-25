package bash

func (__ractx *_ra149ec09aCtx) _ra149ec09aIf38() {
	if __ractx._ra149ec09aCond39() {
		__ractx._ra149ec09aThen40()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond43() bool {
	return __ractx.v2 != "echo a"
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIfInit44() {
	__ractx.v2 = __ractx.v1[0].Text
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep46() {
	__ractx.v0.Fatalf("first atom text = %q", __ractx.v2)
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen45() {
	__ractx._ra149ec09aStep46()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf42() {
	__ractx._ra149ec09aIfInit44()
	if __ractx._ra149ec09aCond43() {
		__ractx._ra149ec09aThen45()
	}
}
func (__ractx *_ra149ec09aCtx) execute() {
	__ractx._ra149ec09aStep1()
	__ractx._ra149ec09aIf2()
	__ractx._ra149ec09aIf6()
	__ractx._ra149ec09aIf10()
	__ractx._ra149ec09aIf14()
	__ractx._ra149ec09aIf18()
	__ractx._ra149ec09aIf22()
	__ractx._ra149ec09aIf26()
	__ractx._ra149ec09aIf30()
	__ractx._ra149ec09aIf34()
	__ractx._ra149ec09aIf38()
	__ractx._ra149ec09aIf42()
}

var _ra149ec09aReturn = &struct{}{}

type _ra149ec09aLoop struct {
	id        int
	breakLoop bool
}

func _ra149ec09aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra149ec09aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra149ec09aReturn {
		panic(value)
	}
}
func _ra149ec09aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra149ec09aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra149ec09aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra149ec09aLoop)
	if !_ra149ec09aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra149ec09aLoopMatches(signal _ra149ec09aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra149ec09aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra149ec09aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
