package kernel

func (__ractx *_ra48e1930Ctx) _ra48e1930Then18() {
	__ractx._ra48e1930Step19()
}
func (__ractx *_ra48e1930Ctx) _ra48e1930If15() {
	__ractx._ra48e1930IfInit17()
	if __ractx._ra48e1930Cond16() {
		__ractx._ra48e1930Then18()
	}
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Cond21() bool {
	return __ractx.v7 != "two"
}
func (__ractx *_ra48e1930Ctx) _ra48e1930IfInit22() {
	__ractx.v7 = mustRead(__ractx.v0, __ractx.v1, "b.txt")
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Step24() {
	__ractx.v0.Fatalf("target content after failure = %q", __ractx.v7)
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Then23() {
	__ractx._ra48e1930Step24()
}
func (__ractx *_ra48e1930Ctx) _ra48e1930If20() {
	__ractx._ra48e1930IfInit22()
	if __ractx._ra48e1930Cond21() {
		__ractx._ra48e1930Then23()
	}
}
func (__ractx *_ra48e1930Ctx) execute() {
	__ractx._ra48e1930Step1()
	__ractx._ra48e1930Range2()
	__ractx._ra48e1930If10()
	__ractx._ra48e1930If15()
	__ractx._ra48e1930If20()
}

var _ra48e1930Return = &struct{}{}

type _ra48e1930Loop struct {
	id        int
	breakLoop bool
}

func _ra48e1930RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra48e1930RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra48e1930Return {
		panic(value)
	}
}
func _ra48e1930RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra48e1930RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra48e1930RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra48e1930Loop)
	if !_ra48e1930LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra48e1930LoopMatches(signal _ra48e1930Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra48e1930All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra48e1930Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
