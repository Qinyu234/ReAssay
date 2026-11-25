package llm

func (__ractx *_ra13e78329Ctx) _ra13e78329Case14() {
	if __ractx._ra13e78329Case2() {
		__ractx._ra13e78329CaseBody3()
		return
	} else {
		__ractx._ra13e78329Case13()
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Switch1() {
	__ractx.t5 = __ractx.v0
	__ractx._ra13e78329Case14()
}
func (__ractx *_ra13e78329Ctx) execute() {
	__ractx._ra13e78329Switch1()
}

var _ra13e78329Return = &struct{}{}

type _ra13e78329Loop struct {
	id        int
	breakLoop bool
}

func _ra13e78329RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra13e78329RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra13e78329Return {
		panic(value)
	}
}
func _ra13e78329RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra13e78329RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra13e78329RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra13e78329Loop)
	if !_ra13e78329LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra13e78329LoopMatches(signal _ra13e78329Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra13e78329All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra13e78329Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
