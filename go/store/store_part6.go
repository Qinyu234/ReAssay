package store

func (__ractx *_raad526d9dCtx) _raad526d9dCond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raad526d9dCtx) _raad526d9dThen15() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_raad526d9dReturn)
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dIf13() {
	if __ractx._raad526d9dCond14() {
		__ractx._raad526d9dThen15()
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dCond17() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raad526d9dCtx) _raad526d9dIfInit18() {
	__ractx.v7 = configure(__ractx.v6)
}
func (__ractx *_raad526d9dCtx) _raad526d9dStep20() {
	__ractx.v6.Close()
}
func (__ractx *_raad526d9dCtx) _raad526d9dThen19() {
	__ractx._raad526d9dStep20()
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v7
		panic(_raad526d9dReturn)
	}
}
func (__ractx *_raad526d9dCtx) _raad526d9dIf16() {
	__ractx._raad526d9dIfInit18()
	if __ractx._raad526d9dCond17() {
		__ractx._raad526d9dThen19()
	}
}
func (__ractx *_raad526d9dCtx) execute() {
	__ractx._raad526d9dStep1()
	__ractx._raad526d9dIf2()
	__ractx._raad526d9dIf5()
	__ractx._raad526d9dStep12()
	__ractx._raad526d9dIf13()
	__ractx._raad526d9dIf16()
	{
		__ractx.t1, __ractx.t2 = prepareStore(__ractx.v6, func(query string) string {
			return query
		}, "")
		panic(_raad526d9dReturn)
	}
}

var _raad526d9dReturn = &struct{}{}

type _raad526d9dLoop struct {
	id        int
	breakLoop bool
}

func _raad526d9dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raad526d9dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raad526d9dReturn {
		panic(value)
	}
}
func _raad526d9dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raad526d9dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raad526d9dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raad526d9dLoop)
	if !_raad526d9dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raad526d9dLoopMatches(signal _raad526d9dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
