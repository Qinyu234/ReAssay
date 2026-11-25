package modelserver

func (__ractx *_ra9993b8bdCtx) execute() {
	__ractx._ra9993b8bdStep1()
	__ractx._ra9993b8bdIf2()
	__ractx._ra9993b8bdStep5()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9993b8bdStep6()
	__ractx._ra9993b8bdIf7()
	{
		deferFn := __ractx.v5.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9993b8bdIf10()
	{
		__ractx.t2 = nil
		panic(_ra9993b8bdReturn)
	}
}

var _ra9993b8bdReturn = &struct{}{}

type _ra9993b8bdLoop struct {
	id        int
	breakLoop bool
}

func _ra9993b8bdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9993b8bdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9993b8bdReturn {
		panic(value)
	}
}
func _ra9993b8bdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9993b8bdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9993b8bdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9993b8bdLoop)
	if !_ra9993b8bdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9993b8bdLoopMatches(signal _ra9993b8bdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9993b8bdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9993b8bdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (l *ledger) count() (result1 int, result2 error) {
	__ractx := &_ra6e65c2e8Ctx{v0: l}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra6e65c2e8RecoverReturn(value)
	}()
	defer func() {
		_ra6e65c2e8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
