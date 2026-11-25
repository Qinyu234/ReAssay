package telemetry

func (__ractx *_ra26d63d2aCtx) _ra26d63d2aThen30() {
	__ractx._ra26d63d2aStep31()
	__ractx._ra26d63d2aStep32()
	__ractx._ra26d63d2aStep33()
	{
		__ractx.t2 = __ractx.v13
		panic(_ra26d63d2aReturn)
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aIf28() {
	if __ractx._ra26d63d2aCond29() {
		__ractx._ra26d63d2aThen30()
	}
}
func (__ractx *_ra26d63d2aCtx) execute() {
	__ractx._ra26d63d2aIf1()
	__ractx._ra26d63d2aStep4()
	__ractx._ra26d63d2aIf5()
	__ractx._ra26d63d2aStep9()
	{
		deferFn := __ractx.v6
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra26d63d2aStep10()
	__ractx._ra26d63d2aIf11()
	__ractx._ra26d63d2aRange15()
	__ractx._ra26d63d2aStep22()
	__ractx._ra26d63d2aStep23()
	__ractx._ra26d63d2aIf24()
	{
		deferFn := __ractx.v11.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra26d63d2aIf28()
	{
		__ractx.t2 = nil
		panic(_ra26d63d2aReturn)
	}
}

var _ra26d63d2aReturn = &struct{}{}

type _ra26d63d2aLoop struct {
	id        int
	breakLoop bool
}

func _ra26d63d2aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra26d63d2aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra26d63d2aReturn {
		panic(value)
	}
}
func _ra26d63d2aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra26d63d2aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra26d63d2aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra26d63d2aLoop)
	if !_ra26d63d2aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra26d63d2aLoopMatches(signal _ra26d63d2aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra26d63d2aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra26d63d2aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
