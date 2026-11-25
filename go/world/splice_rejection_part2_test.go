package world

func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Step19() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Then18() {
	__ractx._rae4d8fd46Step19()
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46If16() {
	if __ractx._rae4d8fd46Cond17() {
		__ractx._rae4d8fd46Then18()
	}
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Cond21() bool {
	return string(__ractx.v5) != "abc"
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Step23() {
	__ractx.v0.Fatalf("file changed after an out-of-bounds failure: %q", __ractx.v5)
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46Then22() {
	__ractx._rae4d8fd46Step23()
}
func (__ractx *_rae4d8fd46Ctx) _rae4d8fd46If20() {
	if __ractx._rae4d8fd46Cond21() {
		__ractx._rae4d8fd46Then22()
	}
}
func (__ractx *_rae4d8fd46Ctx) execute() {
	__ractx._rae4d8fd46Step1()
	__ractx._rae4d8fd46If2()
	__ractx._rae4d8fd46Range7()
	__ractx._rae4d8fd46Step15()
	__ractx._rae4d8fd46If16()
	__ractx._rae4d8fd46If20()
}

var _rae4d8fd46Return = &struct{}{}

type _rae4d8fd46Loop struct {
	id        int
	breakLoop bool
}

func _rae4d8fd46RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae4d8fd46RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae4d8fd46Return {
		panic(value)
	}
}
func _rae4d8fd46RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae4d8fd46RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae4d8fd46RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae4d8fd46Loop)
	if !_rae4d8fd46LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae4d8fd46LoopMatches(signal _rae4d8fd46Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae4d8fd46All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae4d8fd46Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
