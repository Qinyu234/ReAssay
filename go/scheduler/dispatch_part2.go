package scheduler

import "time"

func (__ractx *_ra769be7efCtx) _ra769be7efStep15() {
	__ractx.v4 <- taskResult{index: __ractx.v3, value: __ractx.v8, err: __ractx.v9, started: __ractx.v5, ended: time.Now()}
}
func (__ractx *_ra769be7efCtx) execute() {
	__ractx._ra769be7efStep1()
	__ractx._ra769be7efIf2()
	{
		deferFn := __ractx.v7
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	{
		__ractx.v8 = *new(any)
	}
	{
		__ractx.v9 = *new(error)
	}
	__ractx._ra769be7efStep6()
	__ractx._ra769be7efIf7()
	__ractx._ra769be7efStep15()
}

var _ra769be7efReturn = &struct{}{}

type _ra769be7efLoop struct {
	id        int
	breakLoop bool
}

func _ra769be7efRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra769be7efRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra769be7efReturn {
		panic(value)
	}
}
func _ra769be7efRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra769be7efRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra769be7efRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra769be7efLoop)
	if !_ra769be7efLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra769be7efLoopMatches(signal _ra769be7efLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra769be7efAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra769be7efAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
