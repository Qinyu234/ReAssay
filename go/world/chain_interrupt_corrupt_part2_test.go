package world

func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step21() {
	__ractx.v0.Fatalf("corrupt marker should report an error: ok=%v err=%v", __ractx.v6, __ractx.v7)
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Then20() {
	__ractx._ra6d0e3a72Step21()
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72If17() {
	__ractx._ra6d0e3a72IfInit19()
	if __ractx._ra6d0e3a72Cond18() {
		__ractx._ra6d0e3a72Then20()
	}
}
func (__ractx *_ra6d0e3a72Ctx) execute() {
	__ractx._ra6d0e3a72Step1()
	__ractx._ra6d0e3a72If2()
	__ractx._ra6d0e3a72Step6()
	__ractx._ra6d0e3a72If7()
	__ractx._ra6d0e3a72Step11()
	__ractx._ra6d0e3a72If12()
	__ractx._ra6d0e3a72If17()
}

var _ra6d0e3a72Return = &struct{}{}

type _ra6d0e3a72Loop struct {
	id        int
	breakLoop bool
}

func _ra6d0e3a72RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6d0e3a72RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6d0e3a72Return {
		panic(value)
	}
}
func _ra6d0e3a72RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6d0e3a72RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6d0e3a72RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6d0e3a72Loop)
	if !_ra6d0e3a72LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6d0e3a72LoopMatches(signal _ra6d0e3a72Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6d0e3a72All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6d0e3a72Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
