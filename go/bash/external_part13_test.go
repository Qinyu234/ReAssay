package bash

func (__ractx *_ra470bc1aCtx) execute() {
	__ractx._ra470bc1aStep1()
	__ractx._ra470bc1aIf2()
	__ractx._ra470bc1aRange6()
	__ractx._ra470bc1aStep14()
	__ractx._ra470bc1aStep15()
	__ractx._ra470bc1aStep16()
	__ractx._ra470bc1aIf17()
	__ractx._ra470bc1aIf21()
	__ractx._ra470bc1aIf25()
	__ractx._ra470bc1aIf29()
	__ractx._ra470bc1aRange34()
}

var _ra470bc1aReturn = &struct{}{}

type _ra470bc1aLoop struct {
	id        int
	breakLoop bool
}

func _ra470bc1aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra470bc1aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra470bc1aReturn {
		panic(value)
	}
}
func _ra470bc1aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra470bc1aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra470bc1aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra470bc1aLoop)
	if !_ra470bc1aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra470bc1aLoopMatches(signal _ra470bc1aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra470bc1aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra470bc1aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
