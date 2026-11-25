package hlc

func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step15() {
	__ractx.v0.Fatalf("Counter = %d, want previous local Counter+1 = %d", __ractx.v4.Counter, __ractx.v2.Counter+1)
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Then14() {
	__ractx._ra3ebbd384Step15()
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384If12() {
	if __ractx._ra3ebbd384Cond13() {
		__ractx._ra3ebbd384Then14()
	}
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step16() {
	mustGreater(__ractx.v0, __ractx.v4, __ractx.v2, "return value of Observe for a past stamp")
	mustGreater(__ractx.v0, __ractx.v4, __ractx.v3, "Observe for a past stamp relative to remote")
}
func (__ractx *_ra3ebbd384Ctx) execute() {
	__ractx._ra3ebbd384Step1()
	__ractx._ra3ebbd384Step2()
	__ractx._ra3ebbd384Step3()
	__ractx._ra3ebbd384If4()
	__ractx._ra3ebbd384If8()
	__ractx._ra3ebbd384If12()
	__ractx._ra3ebbd384Step16()
}

var _ra3ebbd384Return = &struct{}{}

type _ra3ebbd384Loop struct {
	id        int
	breakLoop bool
}

func _ra3ebbd384RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3ebbd384RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3ebbd384Return {
		panic(value)
	}
}
func _ra3ebbd384RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3ebbd384RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3ebbd384RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3ebbd384Loop)
	if !_ra3ebbd384LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3ebbd384LoopMatches(signal _ra3ebbd384Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3ebbd384All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3ebbd384Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
