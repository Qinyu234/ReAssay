package kernel

func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7If12() {
	__ractx._ra4b0c4df7IfInit14()
	if __ractx._ra4b0c4df7Cond13() {
		__ractx._ra4b0c4df7Then15()
	}
}
func (__ractx *_ra4b0c4df7Ctx) execute() {
	__ractx._ra4b0c4df7Step1()
	__ractx._ra4b0c4df7If2()
	__ractx._ra4b0c4df7If7()
	__ractx._ra4b0c4df7If12()
}

var _ra4b0c4df7Return = &struct{}{}

type _ra4b0c4df7Loop struct {
	id        int
	breakLoop bool
}

func _ra4b0c4df7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4b0c4df7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4b0c4df7Return {
		panic(value)
	}
}
func _ra4b0c4df7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4b0c4df7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4b0c4df7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4b0c4df7Loop)
	if !_ra4b0c4df7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4b0c4df7LoopMatches(signal _ra4b0c4df7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4b0c4df7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4b0c4df7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
