package main

func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If47() {
	if __ractx._ra2af0bad2Cond48() {
		__ractx._ra2af0bad2Then49()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Else46() {
	__ractx._ra2af0bad2If47()
}
func (__ractx *_ra2af0bad2Ctx) execute() {
	__ractx._ra2af0bad2Step1()
	__ractx._ra2af0bad2If2()
	__ractx._ra2af0bad2Step6()
	__ractx._ra2af0bad2If7()
	__ractx._ra2af0bad2Step11()
	__ractx._ra2af0bad2If12()
	__ractx._ra2af0bad2If17()
	__ractx._ra2af0bad2Step22()
	__ractx._ra2af0bad2If23()
	__ractx._ra2af0bad2If27()
	__ractx._ra2af0bad2Step32()
	__ractx._ra2af0bad2If33()
	__ractx._ra2af0bad2If37()
	__ractx._ra2af0bad2If41()
}

var _ra2af0bad2Return = &struct{}{}

type _ra2af0bad2Loop struct {
	id        int
	breakLoop bool
}

func _ra2af0bad2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2af0bad2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2af0bad2Return {
		panic(value)
	}
}
func _ra2af0bad2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2af0bad2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2af0bad2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2af0bad2Loop)
	if !_ra2af0bad2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2af0bad2LoopMatches(signal _ra2af0bad2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2af0bad2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2af0bad2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
