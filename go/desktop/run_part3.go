package desktop

func (__ractx *_ra45451bc2Ctx) execute() {
	__ractx._ra45451bc2If1()
	__ractx._ra45451bc2If5()
	__ractx._ra45451bc2Step9()
	__ractx._ra45451bc2If10()
	{
		deferFn := __ractx.v4.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra45451bc2Step13()
	__ractx._ra45451bc2If14()
	__ractx._ra45451bc2Step17()
	__ractx._ra45451bc2If18()
	__ractx._ra45451bc2Step22()
	__ractx._ra45451bc2If23()
	__ractx._ra45451bc2Step27()
	__ractx._ra45451bc2If28()
	__ractx._ra45451bc2Step32()
	__ractx._ra45451bc2If33()
	{
		__ractx.t2 = serve(__ractx.v0, __ractx.v10, __ractx.v4)
		panic(_ra45451bc2Return)
	}
}

var _ra45451bc2Return = &struct{}{}

type _ra45451bc2Loop struct {
	id        int
	breakLoop bool
}

func _ra45451bc2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra45451bc2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra45451bc2Return {
		panic(value)
	}
}
func _ra45451bc2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra45451bc2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra45451bc2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra45451bc2Loop)
	if !_ra45451bc2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra45451bc2LoopMatches(signal _ra45451bc2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra45451bc2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra45451bc2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
