package llm

func (__ractx *_rafe5070a2Ctx) _rafe5070a2Post14() {
	__ractx.v3++
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2For5() {
	__ractx._rafe5070a2Init6()
	for __ractx._rafe5070a2Cond7() {
		if _rafe5070a2RunLoop(1, func() {
			__ractx._rafe5070a2Loop8()
		}) {
			return
		}
		__ractx._rafe5070a2Post14()
	}
}
func (__ractx *_rafe5070a2Ctx) execute() {
	__ractx._rafe5070a2If1()
	__ractx._rafe5070a2Step4()
	__ractx._rafe5070a2For5()
	{
		__ractx.t1 = __ractx.v2
		panic(_rafe5070a2Return)
	}
}

var _rafe5070a2Return = &struct{}{}

type _rafe5070a2Loop struct {
	id        int
	breakLoop bool
}

func _rafe5070a2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafe5070a2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafe5070a2Return {
		panic(value)
	}
}
func _rafe5070a2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafe5070a2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafe5070a2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafe5070a2Loop)
	if !_rafe5070a2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafe5070a2LoopMatches(signal _rafe5070a2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafe5070a2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafe5070a2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (d *decoder) delta(s string) {
	__ractx := &_raf7484d4bCtx{v0: d, v1: s}
	defer func() {
		value := recover()
		_raf7484d4bRecoverReturn(value)
	}()
	defer func() {
		_raf7484d4bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf7484d4bCtx struct {
	v0     *decoder
	v1     string
	defers []func()
}
