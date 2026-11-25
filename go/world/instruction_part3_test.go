package world

func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If35() {
	if __ractx._ra74d0fe9Cond36() {
		__ractx._ra74d0fe9Then37()
	}
}
func (__ractx *_ra74d0fe9Ctx) execute() {
	__ractx._ra74d0fe9Step1()
	__ractx._ra74d0fe9Range2()
	__ractx._ra74d0fe9Step10()
	__ractx._ra74d0fe9If11()
	__ractx._ra74d0fe9Step15()
	__ractx._ra74d0fe9If16()
	__ractx._ra74d0fe9If20()
	__ractx._ra74d0fe9If25()
	__ractx._ra74d0fe9Step30()
	__ractx._ra74d0fe9If31()
	__ractx._ra74d0fe9If35()
}

var _ra74d0fe9Return = &struct{}{}

type _ra74d0fe9Loop struct {
	id        int
	breakLoop bool
}

func _ra74d0fe9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra74d0fe9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra74d0fe9Return {
		panic(value)
	}
}
func _ra74d0fe9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra74d0fe9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra74d0fe9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra74d0fe9Loop)
	if !_ra74d0fe9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra74d0fe9LoopMatches(signal _ra74d0fe9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra74d0fe9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra74d0fe9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func keys(world map[string][]byte) map[string]string {
	out := make(map[string]string, len(world))
	for name, content := range world {
		out[name] = string(content)
	}
	return out
}
