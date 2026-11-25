package store

func (__ractx *_ra34bd90aCtx) _ra34bd90aThen12() {
	__ractx._ra34bd90aStep13()
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v7
		panic(_ra34bd90aReturn)
	}
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aIf9() {
	__ractx._ra34bd90aIfInit11()
	if __ractx._ra34bd90aCond10() {
		__ractx._ra34bd90aThen12()
	}
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aCond15() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aIfInit16() {
	__ractx.v8 = ensureEventIDs(__ractx.v0)
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aStep18() {
	__ractx.v0.Close()
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aThen17() {
	__ractx._ra34bd90aStep18()
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v8
		panic(_ra34bd90aReturn)
	}
}
func (__ractx *_ra34bd90aCtx) _ra34bd90aIf14() {
	__ractx._ra34bd90aIfInit16()
	if __ractx._ra34bd90aCond15() {
		__ractx._ra34bd90aThen17()
	}
}
func (__ractx *_ra34bd90aCtx) execute() {
	__ractx._ra34bd90aRange1()
	__ractx._ra34bd90aIf9()
	__ractx._ra34bd90aIf14()
	{
		__ractx.t3, __ractx.t4 = &Store{db: __ractx.v0, rebind: __ractx.v1, lock: __ractx.v2}, nil
		panic(_ra34bd90aReturn)
	}
}

var _ra34bd90aReturn = &struct{}{}

type _ra34bd90aLoop struct {
	id        int
	breakLoop bool
}

func _ra34bd90aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra34bd90aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra34bd90aReturn {
		panic(value)
	}
}
func _ra34bd90aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra34bd90aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra34bd90aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra34bd90aLoop)
	if !_ra34bd90aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra34bd90aLoopMatches(signal _ra34bd90aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra34bd90aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
