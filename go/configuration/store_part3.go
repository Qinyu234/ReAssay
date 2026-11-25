package configuration

func (__ractx *_ra13a96e0fCtx) execute() {
	__ractx._ra13a96e0fIf1()
	__ractx._ra13a96e0fIf4()
	__ractx._ra13a96e0fStep8()
	__ractx._ra13a96e0fIf9()
	__ractx._ra13a96e0fIf16()
	__ractx._ra13a96e0fIf19()
	__ractx._ra13a96e0fStep26()
	__ractx._ra13a96e0fIf27()
	__ractx._ra13a96e0fStep30()
	{
		__ractx.t1, __ractx.t2 = __ractx.v4, nil
		panic(_ra13a96e0fReturn)
	}
}

var _ra13a96e0fReturn = &struct{}{}

type _ra13a96e0fLoop struct {
	id        int
	breakLoop bool
}

func _ra13a96e0fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra13a96e0fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra13a96e0fReturn {
		panic(value)
	}
}
func _ra13a96e0fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra13a96e0fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra13a96e0fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra13a96e0fLoop)
	if !_ra13a96e0fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra13a96e0fLoopMatches(signal _ra13a96e0fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra13a96e0fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra13a96e0fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
