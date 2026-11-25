package agent

import "reassay/store"

func (__ractx *_ra5a684406Ctx) _ra5a684406Range5() {
	__ractx._ra5a684406RangeValue6()
	for __ractx.v4, __ractx.v5 = range __ractx.t9 {
		if _ra5a684406RunLoop(1, func() {
			__ractx._ra5a684406Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra5a684406Ctx) execute() {
	__ractx._ra5a684406If1()
	__ractx._ra5a684406Step4()
	__ractx._ra5a684406Range5()
	{
		__ractx.t2 = Result{Output: store.RenderTodo(__ractx.v3), Todo: __ractx.v3}
		panic(_ra5a684406Return)
	}
}

var _ra5a684406Return = &struct{}{}

type _ra5a684406Loop struct {
	id        int
	breakLoop bool
}

func _ra5a684406RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5a684406RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5a684406Return {
		panic(value)
	}
}
func _ra5a684406RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5a684406RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5a684406RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5a684406Loop)
	if !_ra5a684406LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5a684406LoopMatches(signal _ra5a684406Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5a684406All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5a684406Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func normalizeStatus(status string) (result1 string, result2 bool) {
	__ractx := &_ra939c515cCtx{v0: status}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra939c515cRecoverReturn(value)
	}()
	defer func() {
		_ra939c515cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra939c515cCtx struct {
	v0     string
	t1     string
	t2     bool
	defers []func()
	t4     string
}
