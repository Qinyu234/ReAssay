package store

func (__ractx *_ra9abd28cdCtx) _ra9abd28cdIf12() {
	__ractx._ra9abd28cdIfInit14()
	if __ractx._ra9abd28cdCond13() {
		__ractx._ra9abd28cdThen15()
	}
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdStep16() {
	__ractx.v1.Events = append(__ractx.v1.Events, __ractx.v7)
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdLoop7() {
	{
		__ractx.v5 = *new(string)
	}
	__ractx._ra9abd28cdIf8()
	{
		__ractx.v7 = *new(Event)
	}
	__ractx._ra9abd28cdIf12()
	__ractx._ra9abd28cdStep16()
}
func (__ractx *_ra9abd28cdCtx) _ra9abd28cdFor5() {
	for __ractx._ra9abd28cdCond6() {
		if _ra9abd28cdRunLoop(1, func() {
			__ractx._ra9abd28cdLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra9abd28cdCtx) execute() {
	__ractx._ra9abd28cdStep1()
	__ractx._ra9abd28cdIf2()
	{
		deferFn := __ractx.v3.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9abd28cdFor5()
	{
		__ractx.t2 = __ractx.v3.Err()
		panic(_ra9abd28cdReturn)
	}
}

var _ra9abd28cdReturn = &struct{}{}

type _ra9abd28cdLoop struct {
	id        int
	breakLoop bool
}

func _ra9abd28cdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9abd28cdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9abd28cdReturn {
		panic(value)
	}
}
func _ra9abd28cdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9abd28cdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9abd28cdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9abd28cdLoop)
	if !_ra9abd28cdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9abd28cdLoopMatches(signal _ra9abd28cdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9abd28cdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
