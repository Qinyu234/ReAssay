package llm

func (__ractx *_ra39aae050Ctx) _ra39aae050Step33() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then32() {
	__ractx._ra39aae050Step33()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If30() {
	if __ractx._ra39aae050Cond31() {
		__ractx._ra39aae050Then32()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond35() bool {
	return __ractx.v3.Usage.Reasoning != 3
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step37() {
	__ractx.v0.Fatalf("reasoning tokens were not parsed: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then36() {
	__ractx._ra39aae050Step37()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If34() {
	if __ractx._ra39aae050Cond35() {
		__ractx._ra39aae050Then36()
	}
}
func (__ractx *_ra39aae050Ctx) execute() {
	__ractx._ra39aae050Step1()
	__ractx._ra39aae050Step2()
	__ractx._ra39aae050If3()
	__ractx._ra39aae050If7()
	__ractx._ra39aae050If11()
	__ractx._ra39aae050Step16()
	__ractx._ra39aae050Step17()
	__ractx._ra39aae050If18()
	__ractx._ra39aae050If22()
	__ractx._ra39aae050If26()
	__ractx._ra39aae050If30()
	__ractx._ra39aae050If34()
}

var _ra39aae050Return = &struct{}{}

type _ra39aae050Loop struct {
	id        int
	breakLoop bool
}

func _ra39aae050RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra39aae050RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra39aae050Return {
		panic(value)
	}
}
func _ra39aae050RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra39aae050RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra39aae050RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra39aae050Loop)
	if !_ra39aae050LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra39aae050LoopMatches(signal _ra39aae050Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra39aae050All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
