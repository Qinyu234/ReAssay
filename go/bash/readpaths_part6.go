package bash

func (__ractx *_raa56a4751Ctx) _raa56a4751Case33() {
	if __ractx._raa56a4751Case17() {
		__ractx._raa56a4751CaseBody18()
		return
	} else {
		__ractx._raa56a4751Case32()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case34() {
	if __ractx._raa56a4751Case14() {
		__ractx._raa56a4751CaseBody15()
		return
	} else {
		__ractx._raa56a4751Case33()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case35() {
	if __ractx._raa56a4751Case11() {
		__ractx._raa56a4751CaseBody12()
		return
	} else {
		__ractx._raa56a4751Case34()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case36() {
	if __ractx._raa56a4751Case8() {
		__ractx._raa56a4751CaseBody9()
		return
	} else {
		__ractx._raa56a4751Case35()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case37() {
	if __ractx._raa56a4751Case2() {
		__ractx._raa56a4751CaseBody3()
		return
	} else {
		__ractx._raa56a4751Case36()
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Switch1() {
	__ractx.t4 = __ractx.v1.kind
	__ractx._raa56a4751Case37()
}
func (__ractx *_raa56a4751Ctx) execute() {
	__ractx._raa56a4751Switch1()
}

var _raa56a4751Return = &struct{}{}

type _raa56a4751Loop struct {
	id        int
	breakLoop bool
}

func _raa56a4751RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa56a4751RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa56a4751Return {
		panic(value)
	}
}
func _raa56a4751RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa56a4751RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa56a4751RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa56a4751Loop)
	if !_raa56a4751LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa56a4751LoopMatches(signal _raa56a4751Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa56a4751All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
