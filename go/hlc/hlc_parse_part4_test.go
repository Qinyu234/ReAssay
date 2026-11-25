package hlc

func (__ractx *_ra6ff36c4fCtx) execute() {
	__ractx._ra6ff36c4fStep1()
	__ractx._ra6ff36c4fStep2()
	__ractx._ra6ff36c4fStep3()
	__ractx._ra6ff36c4fStep4()
	__ractx._ra6ff36c4fStep5()
	__ractx._ra6ff36c4fStep6()
	__ractx._ra6ff36c4fStep7()
	__ractx._ra6ff36c4fIf8()
	__ractx._ra6ff36c4fIf12()
}

var _ra6ff36c4fReturn = &struct{}{}

type _ra6ff36c4fLoop struct {
	id        int
	breakLoop bool
}

func _ra6ff36c4fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6ff36c4fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6ff36c4fReturn {
		panic(value)
	}
}
func _ra6ff36c4fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6ff36c4fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6ff36c4fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6ff36c4fLoop)
	if !_ra6ff36c4fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6ff36c4fLoopMatches(signal _ra6ff36c4fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6ff36c4fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6ff36c4fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
