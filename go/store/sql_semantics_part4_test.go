package store

func (__ractx *_ra947fc8fcCtx) _ra947fc8fcIf19() {
	if __ractx._ra947fc8fcCond20() {
		__ractx._ra947fc8fcThen21()
	}
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcCond24() bool {
	return __ractx.v7[0].Time != __ractx.v2
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep26() {
	__ractx.v0.Fatalf("timestamp was changed: stored %d, read %d", __ractx.v2, __ractx.v7[0].Time)
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcThen25() {
	__ractx._ra947fc8fcStep26()
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcIf23() {
	if __ractx._ra947fc8fcCond24() {
		__ractx._ra947fc8fcThen25()
	}
}
func (__ractx *_ra947fc8fcCtx) execute() {
	__ractx._ra947fc8fcStep1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra947fc8fcStep2()
	__ractx._ra947fc8fcStep3()
	__ractx._ra947fc8fcIf4()
	__ractx._ra947fc8fcIf8()
	__ractx._ra947fc8fcStep13()
	__ractx._ra947fc8fcIf14()
	__ractx._ra947fc8fcStep18()
	__ractx._ra947fc8fcIf19()
	__ractx._ra947fc8fcIf23()
}

var _ra947fc8fcReturn = &struct{}{}

type _ra947fc8fcLoop struct {
	id        int
	breakLoop bool
}

func _ra947fc8fcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra947fc8fcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra947fc8fcReturn {
		panic(value)
	}
}
func _ra947fc8fcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra947fc8fcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra947fc8fcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra947fc8fcLoop)
	if !_ra947fc8fcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra947fc8fcLoopMatches(signal _ra947fc8fcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra947fc8fcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra947fc8fcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
