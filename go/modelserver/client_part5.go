package modelserver

func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6If7() {
	if __ractx._rafa6f6be6Cond8() {
		__ractx._rafa6f6be6Then9()
	}
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Cond12() bool {
	return __ractx.v2 == ""
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Step14() {
	__ractx.v2 = "(no error body)"
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Then13() {
	__ractx._rafa6f6be6Step14()
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6If11() {
	if __ractx._rafa6f6be6Cond12() {
		__ractx._rafa6f6be6Then13()
	}
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Step15() {
	__ractx.v5 = []rune(__ractx.v2)
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Cond17() bool {
	return len(__ractx.v5) > maxErrorChars
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Then18() {
	{
		__ractx.t1 = string(__ractx.v5[:maxErrorChars]) + "…"
		panic(_rafa6f6be6Return)
	}
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6If16() {
	if __ractx._rafa6f6be6Cond17() {
		__ractx._rafa6f6be6Then18()
	}
}
func (__ractx *_rafa6f6be6Ctx) execute() {
	__ractx._rafa6f6be6Step1()
	{
		__ractx.v3 = *new(struct {
			Error string `json:"error"`
		})
	}
	__ractx._rafa6f6be6If2()
	__ractx._rafa6f6be6If7()
	__ractx._rafa6f6be6If11()
	__ractx._rafa6f6be6Step15()
	__ractx._rafa6f6be6If16()
	{
		__ractx.t1 = __ractx.v2
		panic(_rafa6f6be6Return)
	}
}

var _rafa6f6be6Return = &struct{}{}

type _rafa6f6be6Loop struct {
	id        int
	breakLoop bool
}

func _rafa6f6be6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafa6f6be6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafa6f6be6Return {
		panic(value)
	}
}
func _rafa6f6be6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafa6f6be6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafa6f6be6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafa6f6be6Loop)
	if !_rafa6f6be6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafa6f6be6LoopMatches(signal _rafa6f6be6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
