package world

func (__ractx *_ra83daf2eaCtx) _ra83daf2eaThen11() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = nil, false, ErrNoBlob{Digest: __ractx.v6}
		panic(_ra83daf2eaReturn)
	}
}
func (__ractx *_ra83daf2eaCtx) _ra83daf2eaIf9() {
	if __ractx._ra83daf2eaCond10() {
		__ractx._ra83daf2eaThen11()
	}
}
func (__ractx *_ra83daf2eaCtx) execute() {
	__ractx._ra83daf2eaStep1()
	__ractx._ra83daf2eaIf2()
	__ractx._ra83daf2eaStep5()
	__ractx._ra83daf2eaIf6()
	__ractx._ra83daf2eaIf9()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = __ractx.v8, true, nil
		panic(_ra83daf2eaReturn)
	}
}

var _ra83daf2eaReturn = &struct{}{}

type _ra83daf2eaLoop struct {
	id        int
	breakLoop bool
}

func _ra83daf2eaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra83daf2eaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra83daf2eaReturn {
		panic(value)
	}
}
func _ra83daf2eaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra83daf2eaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra83daf2eaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra83daf2eaLoop)
	if !_ra83daf2eaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra83daf2eaLoopMatches(signal _ra83daf2eaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra83daf2eaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra83daf2eaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
