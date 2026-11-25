package modelserver_test

func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2For2() {
	__ractx._ra254b4cf2Init3()
	for __ractx._ra254b4cf2Cond4() {
		if _ra254b4cf2RunLoop(1, func() {
			__ractx._ra254b4cf2Loop5()
		}) {
			return
		}
		__ractx._ra254b4cf2Post16()
	}
}
func (__ractx *_ra254b4cf2Ctx) execute() {
	__ractx._ra254b4cf2Step1()
	__ractx._ra254b4cf2For2()
}

var _ra254b4cf2Return = &struct{}{}

type _ra254b4cf2Loop struct {
	id        int
	breakLoop bool
}

func _ra254b4cf2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra254b4cf2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra254b4cf2Return {
		panic(value)
	}
}
func _ra254b4cf2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra254b4cf2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra254b4cf2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra254b4cf2Loop)
	if !_ra254b4cf2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra254b4cf2LoopMatches(signal _ra254b4cf2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra254b4cf2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra254b4cf2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
