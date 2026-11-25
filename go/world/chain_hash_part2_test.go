package world

func (__ractx *_ra1414ba18Ctx) execute() {
	__ractx._ra1414ba18Step1()
	__ractx._ra1414ba18If2()
	__ractx._ra1414ba18Step6()
	__ractx._ra1414ba18If7()
	__ractx._ra1414ba18Step11()
	__ractx._ra1414ba18If12()
}

var _ra1414ba18Return = &struct{}{}

type _ra1414ba18Loop struct {
	id        int
	breakLoop bool
}

func _ra1414ba18RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1414ba18RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1414ba18Return {
		panic(value)
	}
}
func _ra1414ba18RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1414ba18RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1414ba18RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1414ba18Loop)
	if !_ra1414ba18LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1414ba18LoopMatches(signal _ra1414ba18Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1414ba18All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1414ba18Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
