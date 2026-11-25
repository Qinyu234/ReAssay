package executor

func (__ractx *_ra44deff41Ctx) _ra44deff41If7() {
	if __ractx._ra44deff41Cond8() {
		__ractx._ra44deff41Then9()
	}
}
func (__ractx *_ra44deff41Ctx) execute() {
	__ractx._ra44deff41Step1()
	__ractx._ra44deff41Step2()
	__ractx._ra44deff41If3()
	__ractx._ra44deff41If7()
}

var _ra44deff41Return = &struct{}{}

type _ra44deff41Loop struct {
	id        int
	breakLoop bool
}

func _ra44deff41RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra44deff41RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra44deff41Return {
		panic(value)
	}
}
func _ra44deff41RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra44deff41RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra44deff41RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra44deff41Loop)
	if !_ra44deff41LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra44deff41LoopMatches(signal _ra44deff41Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra44deff41All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra44deff41Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
