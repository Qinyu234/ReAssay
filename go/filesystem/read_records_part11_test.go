package filesystem

func (__ractx *_ra8576bf0Ctx) _ra8576bf0If13() {
	if __ractx._ra8576bf0Cond14() {
		__ractx._ra8576bf0Then15()
	}
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Cond18() bool {
	return __ractx.v6 != __ractx.v3
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0IfInit19() {
	__ractx.v6 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step21() {
	__ractx.v0.Fatalf("read entered the chain: %d -> %d", __ractx.v3, __ractx.v6)
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Then20() {
	__ractx._ra8576bf0Step21()
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0If17() {
	__ractx._ra8576bf0IfInit19()
	if __ractx._ra8576bf0Cond18() {
		__ractx._ra8576bf0Then20()
	}
}
func (__ractx *_ra8576bf0Ctx) execute() {
	__ractx._ra8576bf0Step1()
	__ractx._ra8576bf0Step2()
	__ractx._ra8576bf0Step3()
	__ractx._ra8576bf0If4()
	__ractx._ra8576bf0If8()
	__ractx._ra8576bf0Step12()
	__ractx._ra8576bf0If13()
	__ractx._ra8576bf0If17()
}

var _ra8576bf0Return = &struct{}{}

type _ra8576bf0Loop struct {
	id        int
	breakLoop bool
}

func _ra8576bf0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8576bf0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8576bf0Return {
		panic(value)
	}
}
func _ra8576bf0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8576bf0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8576bf0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8576bf0Loop)
	if !_ra8576bf0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8576bf0LoopMatches(signal _ra8576bf0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8576bf0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8576bf0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
