package world

func (__ractx *_ra6cd4596Ctx) _ra6cd4596Then21() {
	__ractx._ra6cd4596Step22()
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596If19() {
	if __ractx._ra6cd4596Cond20() {
		__ractx._ra6cd4596Then21()
	}
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Loop18() {
	__ractx._ra6cd4596If19()
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Range16() {
	__ractx._ra6cd4596RangeValue17()
	for _, __ractx.v5 = range __ractx.t7 {
		if _ra6cd4596RunLoop(1, func() {
			__ractx._ra6cd4596Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra6cd4596Ctx) execute() {
	__ractx._ra6cd4596Step1()
	__ractx._ra6cd4596If2()
	__ractx._ra6cd4596Step7()
	__ractx._ra6cd4596If8()
	__ractx._ra6cd4596If12()
	__ractx._ra6cd4596Range16()
}

var _ra6cd4596Return = &struct{}{}

type _ra6cd4596Loop struct {
	id        int
	breakLoop bool
}

func _ra6cd4596RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6cd4596RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6cd4596Return {
		panic(value)
	}
}
func _ra6cd4596RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6cd4596RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6cd4596RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6cd4596Loop)
	if !_ra6cd4596LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6cd4596LoopMatches(signal _ra6cd4596Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6cd4596All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6cd4596Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
