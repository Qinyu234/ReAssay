package world

func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case43() {
	if __ractx._ra9fb6c476Case9() {
		__ractx._ra9fb6c476CaseBody10()
		return
	} else {
		__ractx._ra9fb6c476Case42()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case44() {
	if __ractx._ra9fb6c476Case2() {
		__ractx._ra9fb6c476CaseBody3()
		return
	} else {
		__ractx._ra9fb6c476Case43()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Switch1() {
	__ractx.t8 = __ractx.v0.Kind
	__ractx._ra9fb6c476Case44()
}
func (__ractx *_ra9fb6c476Ctx) execute() {
	__ractx._ra9fb6c476Switch1()
}

var _ra9fb6c476Return = &struct{}{}

type _ra9fb6c476Loop struct {
	id        int
	breakLoop bool
}

func _ra9fb6c476RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9fb6c476RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9fb6c476Return {
		panic(value)
	}
}
func _ra9fb6c476RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9fb6c476RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9fb6c476RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9fb6c476Loop)
	if !_ra9fb6c476LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9fb6c476LoopMatches(signal _ra9fb6c476Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9fb6c476All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9fb6c476Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
