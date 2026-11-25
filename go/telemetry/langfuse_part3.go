package telemetry

func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCase40() {
	if __ractx._ra77b0c0dcCase14() {
		__ractx._ra77b0c0dcCaseBody15()
		return
	} else {
		__ractx._ra77b0c0dcCase39()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCase41() {
	if __ractx._ra77b0c0dcCase11() {
		__ractx._ra77b0c0dcCaseBody12()
		return
	} else {
		__ractx._ra77b0c0dcCase40()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcSwitch10() {
	__ractx.t11 = __ractx.v0
	__ractx._ra77b0c0dcCase41()
}
func (__ractx *_ra77b0c0dcCtx) execute() {
	__ractx._ra77b0c0dcStep1()
	__ractx._ra77b0c0dcIf2()
	__ractx._ra77b0c0dcSwitch10()
	{
		__ractx.t2 = __ractx.v3
		panic(_ra77b0c0dcReturn)
	}
}

var _ra77b0c0dcReturn = &struct{}{}

type _ra77b0c0dcLoop struct {
	id        int
	breakLoop bool
}

func _ra77b0c0dcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra77b0c0dcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra77b0c0dcReturn {
		panic(value)
	}
}
func _ra77b0c0dcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra77b0c0dcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra77b0c0dcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra77b0c0dcLoop)
	if !_ra77b0c0dcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra77b0c0dcLoopMatches(signal _ra77b0c0dcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra77b0c0dcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra77b0c0dcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
