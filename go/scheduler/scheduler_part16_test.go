package scheduler

func (__ractx *_ra2f76c9eCtx) _ra2f76c9eIf8() {
	if __ractx._ra2f76c9eCond9() {
		__ractx._ra2f76c9eThen10()
	}
}
func (__ractx *_ra2f76c9eCtx) execute() {
	__ractx._ra2f76c9eStep1()
	__ractx._ra2f76c9eStep2()
	__ractx._ra2f76c9eIf3()
	__ractx._ra2f76c9eStep7()
	__ractx._ra2f76c9eIf8()
}

var _ra2f76c9eReturn = &struct{}{}

type _ra2f76c9eLoop struct {
	id        int
	breakLoop bool
}

func _ra2f76c9eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2f76c9eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2f76c9eReturn {
		panic(value)
	}
}
func _ra2f76c9eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2f76c9eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2f76c9eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2f76c9eLoop)
	if !_ra2f76c9eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2f76c9eLoopMatches(signal _ra2f76c9eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2f76c9eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2f76c9eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
