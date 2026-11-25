package world

import "sync"

func (__ractx *_ra65da0dfaCtx) _ra65da0dfaIf32() {
	if __ractx._ra65da0dfaCond33() {
		__ractx._ra65da0dfaThen34()
	}
}
func (__ractx *_ra65da0dfaCtx) execute() {
	__ractx._ra65da0dfaStep1()
	__ractx._ra65da0dfaIf2()
	__ractx._ra65da0dfaStep5()
	__ractx._ra65da0dfaIf6()
	__ractx._ra65da0dfaStep9()
	{
		deferFn := __ractx.v8
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra65da0dfaStep10()
	{
		__ractx.v11 = *new(sync.WaitGroup)
	}
	__ractx._ra65da0dfaFor11()
	__ractx._ra65da0dfaStep18()
	__ractx._ra65da0dfaStep19()
	{
		__ractx.v13 = *new(error)
	}
	__ractx._ra65da0dfaRange20()
	__ractx._ra65da0dfaIf32()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra65da0dfaReturn)
	}
}

var _ra65da0dfaReturn = &struct{}{}

type _ra65da0dfaLoop struct {
	id        int
	breakLoop bool
}

func _ra65da0dfaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra65da0dfaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra65da0dfaReturn {
		panic(value)
	}
}
func _ra65da0dfaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra65da0dfaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra65da0dfaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra65da0dfaLoop)
	if !_ra65da0dfaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra65da0dfaLoopMatches(signal _ra65da0dfaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra65da0dfaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra65da0dfaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
