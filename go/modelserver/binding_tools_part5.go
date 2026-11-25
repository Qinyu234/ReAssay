package modelserver

func (__ractx *_ra91bbc302Ctx) _ra91bbc302Range1() {
	__ractx._ra91bbc302RangeValue2()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra91bbc302RunLoop(1, func() {
			__ractx._ra91bbc302Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra91bbc302Ctx) execute() {
	__ractx._ra91bbc302Range1()
	{
		__ractx.t2 = false
		panic(_ra91bbc302Return)
	}
}

var _ra91bbc302Return = &struct{}{}

type _ra91bbc302Loop struct {
	id        int
	breakLoop bool
}

func _ra91bbc302RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra91bbc302RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra91bbc302Return {
		panic(value)
	}
}
func _ra91bbc302RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra91bbc302RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra91bbc302RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra91bbc302Loop)
	if !_ra91bbc302LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra91bbc302LoopMatches(signal _ra91bbc302Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra91bbc302All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra91bbc302Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
