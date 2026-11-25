package world

func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If37() {
	if __ractx._ra5395a9a0Cond38() {
		__ractx._ra5395a9a0Then39()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step41() {
	assertNoPending(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra5395a9a0Ctx) execute() {
	__ractx._ra5395a9a0Step1()
	__ractx._ra5395a9a0If2()
	__ractx._ra5395a9a0Step6()
	__ractx._ra5395a9a0If7()
	__ractx._ra5395a9a0Step12()
	__ractx._ra5395a9a0If13()
	__ractx._ra5395a9a0Step17()
	__ractx._ra5395a9a0If18()
	__ractx._ra5395a9a0If22()
	__ractx._ra5395a9a0Step27()
	__ractx._ra5395a9a0If28()
	__ractx._ra5395a9a0Step32()
	__ractx._ra5395a9a0If33()
	__ractx._ra5395a9a0If37()
	__ractx._ra5395a9a0Step41()
}

var _ra5395a9a0Return = &struct{}{}

type _ra5395a9a0Loop struct {
	id        int
	breakLoop bool
}

func _ra5395a9a0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5395a9a0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5395a9a0Return {
		panic(value)
	}
}
func _ra5395a9a0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5395a9a0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5395a9a0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5395a9a0Loop)
	if !_ra5395a9a0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5395a9a0LoopMatches(signal _ra5395a9a0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5395a9a0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5395a9a0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
