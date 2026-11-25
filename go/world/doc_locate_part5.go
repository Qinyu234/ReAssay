package world

func (__ractx *_rad8a9f535Ctx) _rad8a9f535Case10() {
	if __ractx._rad8a9f535Case4() {
		__ractx._rad8a9f535CaseBody5()
		return
	} else {
		__ractx._rad8a9f535SwitchDefault6()
	}
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535Case11() {
	if __ractx._rad8a9f535Case2() {
		__ractx._rad8a9f535CaseBody3()
		return
	} else {
		__ractx._rad8a9f535Case10()
	}
}
func (__ractx *_rad8a9f535Ctx) _rad8a9f535Switch1() {
	__ractx.t6 = len(__ractx.v0)
	__ractx._rad8a9f535Case11()
}
func (__ractx *_rad8a9f535Ctx) execute() {
	__ractx._rad8a9f535Switch1()
}

var _rad8a9f535Return = &struct{}{}

type _rad8a9f535Loop struct {
	id        int
	breakLoop bool
}

func _rad8a9f535RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad8a9f535RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad8a9f535Return {
		panic(value)
	}
}
func _rad8a9f535RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad8a9f535RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad8a9f535RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad8a9f535Loop)
	if !_rad8a9f535LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad8a9f535LoopMatches(signal _rad8a9f535Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad8a9f535All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad8a9f535Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
