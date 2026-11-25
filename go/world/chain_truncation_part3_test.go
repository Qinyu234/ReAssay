package world

func (__ractx *_ra8f907e84Ctx) execute() {
	__ractx._ra8f907e84Step1()
	__ractx._ra8f907e84If2()
	__ractx._ra8f907e84Step6()
	__ractx._ra8f907e84If7()
	__ractx._ra8f907e84Step11()
	__ractx._ra8f907e84If12()
	__ractx._ra8f907e84Step17()
	__ractx._ra8f907e84If18()
	__ractx._ra8f907e84If22()
	__ractx._ra8f907e84Step26()
	__ractx._ra8f907e84If27()
	__ractx._ra8f907e84If32()
}

var _ra8f907e84Return = &struct{}{}

type _ra8f907e84Loop struct {
	id        int
	breakLoop bool
}

func _ra8f907e84RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8f907e84RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8f907e84Return {
		panic(value)
	}
}
func _ra8f907e84RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8f907e84RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8f907e84RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8f907e84Loop)
	if !_ra8f907e84LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8f907e84LoopMatches(signal _ra8f907e84Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8f907e84All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8f907e84Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
