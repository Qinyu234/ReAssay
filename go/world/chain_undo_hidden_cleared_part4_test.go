package world

func (__ractx *_ra207e03d4Ctx) _ra207e03d4Step61() {
	assertNoHiddenFile(__ractx.v0, __ractx.v11)
	assertNoPending(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra207e03d4Ctx) execute() {
	__ractx._ra207e03d4Step1()
	__ractx._ra207e03d4If2()
	__ractx._ra207e03d4If6()
	__ractx._ra207e03d4Step11()
	__ractx._ra207e03d4If12()
	__ractx._ra207e03d4If16()
	__ractx._ra207e03d4Step21()
	__ractx._ra207e03d4If22()
	__ractx._ra207e03d4If26()
	__ractx._ra207e03d4If31()
	__ractx._ra207e03d4Step36()
	__ractx._ra207e03d4If37()
	__ractx._ra207e03d4Step41()
	__ractx._ra207e03d4If42()
	__ractx._ra207e03d4If46()
	__ractx._ra207e03d4Step51()
	__ractx._ra207e03d4If52()
	__ractx._ra207e03d4Step56()
	__ractx._ra207e03d4If57()
	__ractx._ra207e03d4Step61()
}

var _ra207e03d4Return = &struct{}{}

type _ra207e03d4Loop struct {
	id        int
	breakLoop bool
}

func _ra207e03d4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra207e03d4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra207e03d4Return {
		panic(value)
	}
}
func _ra207e03d4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra207e03d4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra207e03d4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra207e03d4Loop)
	if !_ra207e03d4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra207e03d4LoopMatches(signal _ra207e03d4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra207e03d4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra207e03d4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
