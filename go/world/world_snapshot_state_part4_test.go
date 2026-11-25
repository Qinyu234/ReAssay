package world

func (__ractx *_ra84f3c8baCtx) _ra84f3c8baIf16() {
	if __ractx._ra84f3c8baCond17() {
		__ractx._ra84f3c8baThen18()
	}
}
func (__ractx *_ra84f3c8baCtx) execute() {
	__ractx._ra84f3c8baStep1()
	__ractx._ra84f3c8baIf2()
	__ractx._ra84f3c8baStep6()
	__ractx._ra84f3c8baIf7()
	__ractx._ra84f3c8baIf11()
	__ractx._ra84f3c8baStep15()
	__ractx._ra84f3c8baIf16()
}

var _ra84f3c8baReturn = &struct{}{}

type _ra84f3c8baLoop struct {
	id        int
	breakLoop bool
}

func _ra84f3c8baRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra84f3c8baRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra84f3c8baReturn {
		panic(value)
	}
}
func _ra84f3c8baRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra84f3c8baRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra84f3c8baRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra84f3c8baLoop)
	if !_ra84f3c8baLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra84f3c8baLoopMatches(signal _ra84f3c8baLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra84f3c8baAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra84f3c8baAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
