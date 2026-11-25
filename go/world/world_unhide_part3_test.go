package world

func (__ractx *_ra56316087Ctx) _ra56316087Step41() {
	__ractx.v0.Fatalf("Unhide failed when the parent directory exists: %v", __ractx.v9)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then40() {
	__ractx._ra56316087Step41()
}
func (__ractx *_ra56316087Ctx) _ra56316087If37() {
	__ractx._ra56316087IfInit39()
	if __ractx._ra56316087Cond38() {
		__ractx._ra56316087Then40()
	}
}
func (__ractx *_ra56316087Ctx) _ra56316087Cond43() bool {
	return __ractx.v11 != nil || __ractx.v10 != "x"
}
func (__ractx *_ra56316087Ctx) _ra56316087IfInit44() {
	__ractx.v10, __ractx.v11 = __ractx.v1.Read("a/f")
}
func (__ractx *_ra56316087Ctx) _ra56316087Step46() {
	__ractx.v0.Fatalf("a/f = %q, %v", __ractx.v10, __ractx.v11)
}
func (__ractx *_ra56316087Ctx) _ra56316087Then45() {
	__ractx._ra56316087Step46()
}
func (__ractx *_ra56316087Ctx) _ra56316087If42() {
	__ractx._ra56316087IfInit44()
	if __ractx._ra56316087Cond43() {
		__ractx._ra56316087Then45()
	}
}
func (__ractx *_ra56316087Ctx) execute() {
	__ractx._ra56316087Step1()
	__ractx._ra56316087If2()
	__ractx._ra56316087If7()
	__ractx._ra56316087If12()
	__ractx._ra56316087If17()
	__ractx._ra56316087If22()
	__ractx._ra56316087If27()
	__ractx._ra56316087If32()
	__ractx._ra56316087If37()
	__ractx._ra56316087If42()
}

var _ra56316087Return = &struct{}{}

type _ra56316087Loop struct {
	id        int
	breakLoop bool
}

func _ra56316087RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra56316087RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra56316087Return {
		panic(value)
	}
}
func _ra56316087RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra56316087RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra56316087RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra56316087Loop)
	if !_ra56316087LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra56316087LoopMatches(signal _ra56316087Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra56316087All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
