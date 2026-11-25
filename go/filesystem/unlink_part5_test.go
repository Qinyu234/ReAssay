package filesystem

func (__ractx *_ra7b311780Ctx) _ra7b311780If12() {
	if __ractx._ra7b311780Cond13() {
		__ractx._ra7b311780Then14()
	}
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Cond17() bool {
	return __ractx.v8 != nil || len(__ractx.v7) != 0
}
func (__ractx *_ra7b311780Ctx) _ra7b311780IfInit18() {
	__ractx.v7, __ractx.v8 = __ractx.v3.Records()
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Step20() {
	__ractx.v0.Fatalf("extra records on the chain: %d, %v", len(__ractx.v7), __ractx.v8)
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Then19() {
	__ractx._ra7b311780Step20()
}
func (__ractx *_ra7b311780Ctx) _ra7b311780If16() {
	__ractx._ra7b311780IfInit18()
	if __ractx._ra7b311780Cond17() {
		__ractx._ra7b311780Then19()
	}
}
func (__ractx *_ra7b311780Ctx) execute() {
	__ractx._ra7b311780Step1()
	__ractx._ra7b311780Step2()
	__ractx._ra7b311780If3()
	__ractx._ra7b311780Step7()
	__ractx._ra7b311780If8()
	__ractx._ra7b311780If12()
	__ractx._ra7b311780If16()
}

var _ra7b311780Return = &struct{}{}

type _ra7b311780Loop struct {
	id        int
	breakLoop bool
}

func _ra7b311780RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7b311780RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7b311780Return {
		panic(value)
	}
}
func _ra7b311780RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7b311780RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7b311780RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7b311780Loop)
	if !_ra7b311780LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7b311780LoopMatches(signal _ra7b311780Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7b311780All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7b311780Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
