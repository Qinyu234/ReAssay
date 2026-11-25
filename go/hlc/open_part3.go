package hlc

func (__ractx *_ra43d2760aCtx) _ra43d2760aStep35() {
	__ractx.v6.started = __ractx.v9.Wall != 0 || __ractx.v9.Counter != 0
}
func (__ractx *_ra43d2760aCtx) execute() {
	__ractx._ra43d2760aIf1()
	__ractx._ra43d2760aStep4()
	__ractx._ra43d2760aSwitch5()
	__ractx._ra43d2760aStep15()
	__ractx._ra43d2760aIf16()
	__ractx._ra43d2760aStep19()
	__ractx._ra43d2760aIf20()
	__ractx._ra43d2760aIf26()
	{
		__ractx.v9 = *new(diskState)
	}
	__ractx._ra43d2760aIf29()
	__ractx._ra43d2760aStep33()
	__ractx._ra43d2760aStep34()
	__ractx._ra43d2760aStep35()
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, nil
		panic(_ra43d2760aReturn)
	}
}

var _ra43d2760aReturn = &struct{}{}

type _ra43d2760aLoop struct {
	id        int
	breakLoop bool
}

func _ra43d2760aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra43d2760aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra43d2760aReturn {
		panic(value)
	}
}
func _ra43d2760aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra43d2760aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra43d2760aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra43d2760aLoop)
	if !_ra43d2760aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra43d2760aLoopMatches(signal _ra43d2760aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra43d2760aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra43d2760aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
