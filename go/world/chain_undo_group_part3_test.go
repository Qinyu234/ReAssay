package world

func (__ractx *_ra85a67d87Ctx) _ra85a67d87If37() {
	__ractx._ra85a67d87IfInit39()
	if __ractx._ra85a67d87Cond38() {
		__ractx._ra85a67d87Then40()
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Loop36() {
	__ractx._ra85a67d87If37()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Range34() {
	__ractx._ra85a67d87RangeValue35()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra85a67d87RunLoop(1, func() {
			__ractx._ra85a67d87Loop36()
		}) {
			return
		}
	}
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Cond43() bool {
	return !__ractx.v9
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87IfInit44() {
	__ractx.v9, _ = __ractx.v1.ExistsFile("a.txt")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Step46() {
	__ractx.v0.Fatal("the g1 file should be untouched")
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87Then45() {
	__ractx._ra85a67d87Step46()
}
func (__ractx *_ra85a67d87Ctx) _ra85a67d87If42() {
	__ractx._ra85a67d87IfInit44()
	if __ractx._ra85a67d87Cond43() {
		__ractx._ra85a67d87Then45()
	}
}
func (__ractx *_ra85a67d87Ctx) execute() {
	__ractx._ra85a67d87Step1()
	__ractx._ra85a67d87If2()
	__ractx._ra85a67d87Step6()
	__ractx._ra85a67d87If7()
	__ractx._ra85a67d87If11()
	__ractx._ra85a67d87If15()
	__ractx._ra85a67d87If20()
	__ractx._ra85a67d87Step25()
	__ractx._ra85a67d87If26()
	__ractx._ra85a67d87If30()
	__ractx._ra85a67d87Range34()
	__ractx._ra85a67d87If42()
}

var _ra85a67d87Return = &struct{}{}

type _ra85a67d87Loop struct {
	id        int
	breakLoop bool
}

func _ra85a67d87RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85a67d87RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85a67d87Return {
		panic(value)
	}
}
func _ra85a67d87RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85a67d87RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85a67d87RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85a67d87Loop)
	if !_ra85a67d87LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85a67d87LoopMatches(signal _ra85a67d87Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
