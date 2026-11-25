package world

func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Step10() {
	__ractx.v0.Fatalf("list: %v", __ractx.v5)
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Then9() {
	__ractx._ra6b7e5c91Step10()
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91If7() {
	if __ractx._ra6b7e5c91Cond8() {
		__ractx._ra6b7e5c91Then9()
	}
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Cond12() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Step14() {
	__ractx.v0.Fatalf("hostile paths leaked into the world: %v", __ractx.v4)
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91Then13() {
	__ractx._ra6b7e5c91Step14()
}
func (__ractx *_ra6b7e5c91Ctx) _ra6b7e5c91If11() {
	if __ractx._ra6b7e5c91Cond12() {
		__ractx._ra6b7e5c91Then13()
	}
}
func (__ractx *_ra6b7e5c91Ctx) execute() {
	__ractx._ra6b7e5c91Step1()
	__ractx._ra6b7e5c91Range2()
	__ractx._ra6b7e5c91Step6()
	__ractx._ra6b7e5c91If7()
	__ractx._ra6b7e5c91If11()
}

var _ra6b7e5c91Return = &struct{}{}

type _ra6b7e5c91Loop struct {
	id        int
	breakLoop bool
}

func _ra6b7e5c91RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6b7e5c91RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6b7e5c91Return {
		panic(value)
	}
}
func _ra6b7e5c91RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6b7e5c91RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6b7e5c91RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6b7e5c91Loop)
	if !_ra6b7e5c91LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6b7e5c91LoopMatches(signal _ra6b7e5c91Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6b7e5c91All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6b7e5c91Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
