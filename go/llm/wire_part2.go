package llm

func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case15() {
	if __ractx._ra5282bf88Case9() {
		__ractx._ra5282bf88CaseBody10()
		return
	} else {
		__ractx._ra5282bf88Case14()
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case16() {
	if __ractx._ra5282bf88Case7() {
		__ractx._ra5282bf88CaseBody8()
		return
	} else {
		__ractx._ra5282bf88Case15()
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case17() {
	if __ractx._ra5282bf88Case5() {
		__ractx._ra5282bf88CaseBody6()
		return
	} else {
		__ractx._ra5282bf88Case16()
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Switch4() {
	__ractx.t7 = __ractx.v0
	__ractx._ra5282bf88Case17()
}
func (__ractx *_ra5282bf88Ctx) execute() {
	__ractx._ra5282bf88If1()
	__ractx._ra5282bf88Switch4()
}

var _ra5282bf88Return = &struct{}{}

type _ra5282bf88Loop struct {
	id        int
	breakLoop bool
}

func _ra5282bf88RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5282bf88RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5282bf88Return {
		panic(value)
	}
}
func _ra5282bf88RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5282bf88RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5282bf88RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5282bf88Loop)
	if !_ra5282bf88LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5282bf88LoopMatches(signal _ra5282bf88Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5282bf88All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5282bf88Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
