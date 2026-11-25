package filesystem

func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Then19() {
	__ractx._ra3ecb7a25Step20()
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25If16() {
	__ractx._ra3ecb7a25IfInit18()
	if __ractx._ra3ecb7a25Cond17() {
		__ractx._ra3ecb7a25Then19()
	}
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Cond22() bool {
	return __ractx.v7 != "one two one"
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25IfInit23() {
	__ractx.v7, _ = __ractx.v2.Read("a.txt")
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Step25() {
	__ractx.v0.Fatalf("content after undo = %q", __ractx.v7)
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25Then24() {
	__ractx._ra3ecb7a25Step25()
}
func (__ractx *_ra3ecb7a25Ctx) _ra3ecb7a25If21() {
	__ractx._ra3ecb7a25IfInit23()
	if __ractx._ra3ecb7a25Cond22() {
		__ractx._ra3ecb7a25Then24()
	}
}
func (__ractx *_ra3ecb7a25Ctx) execute() {
	__ractx._ra3ecb7a25Step1()
	__ractx._ra3ecb7a25Step2()
	__ractx._ra3ecb7a25If3()
	__ractx._ra3ecb7a25If7()
	__ractx._ra3ecb7a25If11()
	__ractx._ra3ecb7a25If16()
	__ractx._ra3ecb7a25If21()
}

var _ra3ecb7a25Return = &struct{}{}

type _ra3ecb7a25Loop struct {
	id        int
	breakLoop bool
}

func _ra3ecb7a25RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3ecb7a25RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3ecb7a25Return {
		panic(value)
	}
}
func _ra3ecb7a25RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3ecb7a25RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3ecb7a25RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3ecb7a25Loop)
	if !_ra3ecb7a25LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3ecb7a25LoopMatches(signal _ra3ecb7a25Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3ecb7a25All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3ecb7a25Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
