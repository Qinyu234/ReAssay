package kernel

func (__ractx *_ra1a46dc6dCtx) execute() {
	__ractx._ra1a46dc6dStep1()
	__ractx._ra1a46dc6dIf2()
	__ractx._ra1a46dc6dIf7()
	__ractx._ra1a46dc6dStep12()
	__ractx._ra1a46dc6dIf13()
	__ractx._ra1a46dc6dStep18()
	__ractx._ra1a46dc6dIf19()
	__ractx._ra1a46dc6dIf23()
	__ractx._ra1a46dc6dIf27()
	__ractx._ra1a46dc6dStep31()
	__ractx._ra1a46dc6dIf32()
	__ractx._ra1a46dc6dStep36()
	__ractx._ra1a46dc6dIf37()
	__ractx._ra1a46dc6dIf41()
	__ractx._ra1a46dc6dIf45()
	__ractx._ra1a46dc6dIf50()
	__ractx._ra1a46dc6dIf55()
}

var _ra1a46dc6dReturn = &struct{}{}

type _ra1a46dc6dLoop struct {
	id        int
	breakLoop bool
}

func _ra1a46dc6dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1a46dc6dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1a46dc6dReturn {
		panic(value)
	}
}
func _ra1a46dc6dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1a46dc6dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1a46dc6dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1a46dc6dLoop)
	if !_ra1a46dc6dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1a46dc6dLoopMatches(signal _ra1a46dc6dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1a46dc6dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1a46dc6dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
