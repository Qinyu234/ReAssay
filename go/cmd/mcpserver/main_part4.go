package main

func (__ractx *_raf13f48faCtx) execute() {
	__ractx._raf13f48faStep1()
	__ractx._raf13f48faStep2()
	__ractx._raf13f48faStep3()
	__ractx._raf13f48faStep4()
	__ractx._raf13f48faStep5()
	__ractx._raf13f48faStep6()
	__ractx._raf13f48faStep7()
	__ractx._raf13f48faStep8()
	__ractx._raf13f48faStep9()
	__ractx._raf13f48faIf10()
	__ractx._raf13f48faIf14()
	__ractx._raf13f48faStep22()
	__ractx._raf13f48faIf23()
	__ractx._raf13f48faStep31()
	__ractx._raf13f48faIf32()
	__ractx._raf13f48faStep36()
	__ractx._raf13f48faIf37()
	{
		deferFn := __ractx.v17.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raf13f48faStep41()
	__ractx._raf13f48faIf42()
	__ractx._raf13f48faStep46()
	__ractx._raf13f48faStep47()
	__ractx._raf13f48faStep48()
	__ractx._raf13f48faIf49()
	__ractx._raf13f48faStep55()
	__ractx._raf13f48faStep56()
	{
		deferFn := __ractx.v22
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raf13f48faStep57()
}

var _raf13f48faReturn = &struct{}{}

type _raf13f48faLoop struct {
	id        int
	breakLoop bool
}

func _raf13f48faRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf13f48faRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf13f48faReturn {
		panic(value)
	}
}
func _raf13f48faRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf13f48faRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf13f48faRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf13f48faLoop)
	if !_raf13f48faLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf13f48faLoopMatches(signal _raf13f48faLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf13f48faAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf13f48faAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
