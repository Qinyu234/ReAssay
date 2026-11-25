package world

func (__ractx *_raa04f51baCtx) _raa04f51baCase42() {
	if __ractx._raa04f51baCase6() {
		__ractx._raa04f51baCaseBody7()
		return
	} else {
		__ractx._raa04f51baCase41()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baSwitch5() {
	__ractx.t5 = __ractx.v2.Kind
	__ractx._raa04f51baCase42()
}
func (__ractx *_raa04f51baCtx) execute() {
	__ractx._raa04f51baStep1()
	__ractx._raa04f51baIf2()
	__ractx._raa04f51baSwitch5()
}

var _raa04f51baReturn = &struct{}{}

type _raa04f51baLoop struct {
	id        int
	breakLoop bool
}

func _raa04f51baRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa04f51baRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa04f51baReturn {
		panic(value)
	}
}
func _raa04f51baRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa04f51baRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa04f51baRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa04f51baLoop)
	if !_raa04f51baLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa04f51baLoopMatches(signal _raa04f51baLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa04f51baAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa04f51baAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
