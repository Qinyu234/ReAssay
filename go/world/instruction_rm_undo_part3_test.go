package world

func (__ractx *_rad9082d77Ctx) _rad9082d77Then38() {
	__ractx._rad9082d77Step39()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If36() {
	if __ractx._rad9082d77Cond37() {
		__ractx._rad9082d77Then38()
	}
}
func (__ractx *_rad9082d77Ctx) execute() {
	__ractx._rad9082d77Step1()
	__ractx._rad9082d77If2()
	__ractx._rad9082d77Step7()
	__ractx._rad9082d77If8()
	__ractx._rad9082d77If12()
	__ractx._rad9082d77If17()
	__ractx._rad9082d77If22()
	__ractx._rad9082d77If26()
	__ractx._rad9082d77Step31()
	__ractx._rad9082d77If32()
	__ractx._rad9082d77If36()
}

var _rad9082d77Return = &struct{}{}

type _rad9082d77Loop struct {
	id        int
	breakLoop bool
}

func _rad9082d77RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad9082d77RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad9082d77Return {
		panic(value)
	}
}
func _rad9082d77RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad9082d77RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad9082d77RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad9082d77Loop)
	if !_rad9082d77LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad9082d77LoopMatches(signal _rad9082d77Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad9082d77All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad9082d77Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
