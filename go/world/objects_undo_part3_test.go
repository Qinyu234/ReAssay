package world

func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77Then40() {
	__ractx._ra8ded9c77Step41()
}
func (__ractx *_ra8ded9c77Ctx) _ra8ded9c77If38() {
	if __ractx._ra8ded9c77Cond39() {
		__ractx._ra8ded9c77Then40()
	}
}
func (__ractx *_ra8ded9c77Ctx) execute() {
	__ractx._ra8ded9c77Step1()
	__ractx._ra8ded9c77If2()
	__ractx._ra8ded9c77Step7()
	__ractx._ra8ded9c77If8()
	__ractx._ra8ded9c77If12()
	__ractx._ra8ded9c77If17()
	__ractx._ra8ded9c77Step22()
	__ractx._ra8ded9c77If23()
	__ractx._ra8ded9c77If28()
	__ractx._ra8ded9c77Step33()
	__ractx._ra8ded9c77If34()
	__ractx._ra8ded9c77If38()
}

var _ra8ded9c77Return = &struct{}{}

type _ra8ded9c77Loop struct {
	id        int
	breakLoop bool
}

func _ra8ded9c77RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8ded9c77RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8ded9c77Return {
		panic(value)
	}
}
func _ra8ded9c77RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8ded9c77RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8ded9c77RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8ded9c77Loop)
	if !_ra8ded9c77LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8ded9c77LoopMatches(signal _ra8ded9c77Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8ded9c77All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8ded9c77Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
