package modelserver

func _ra80cae6c7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra80cae6c7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra80cae6c7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra80cae6c7Loop)
	if !_ra80cae6c7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra80cae6c7LoopMatches(signal _ra80cae6c7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra80cae6c7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra80cae6c7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateMessage(event AppendEventRequest) (result1 error) {
	__ractx := &_rafc4a99d4Ctx{v0: event}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafc4a99d4RecoverReturn(value)
	}()
	defer func() {
		_rafc4a99d4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafc4a99d4Ctx struct {
	v0     AppendEventRequest
	t1     error
	defers []func()
}

func (__ractx *_rafc4a99d4Ctx) _rafc4a99d4Cond2() bool {
	return __ractx.v0.Dir != "out" || (__ractx.v0.Role != "user" && __ractx.v0.Role != "tool")
}
func (__ractx *_rafc4a99d4Ctx) _rafc4a99d4Then3() {
	{
		__ractx.t1 = fail(errInvalid, "public messages must be outbound user or tool events")
		panic(_rafc4a99d4Return)
	}
}
func (__ractx *_rafc4a99d4Ctx) _rafc4a99d4If1() {
	if __ractx._rafc4a99d4Cond2() {
		__ractx._rafc4a99d4Then3()
	}
}
func (__ractx *_rafc4a99d4Ctx) _rafc4a99d4Cond5() bool {
	return __ractx.v0.Role == "tool" && __ractx.v0.ToolCallID == ""
}
func (__ractx *_rafc4a99d4Ctx) _rafc4a99d4Then6() {
	{
		__ractx.t1 = fail(errInvalid, "tool messages require tool_call_id")
		panic(_rafc4a99d4Return)
	}
}
func (__ractx *_rafc4a99d4Ctx) _rafc4a99d4If4() {
	if __ractx._rafc4a99d4Cond5() {
		__ractx._rafc4a99d4Then6()
	}
}
func (__ractx *_rafc4a99d4Ctx) execute() {
	__ractx._rafc4a99d4If1()
	__ractx._rafc4a99d4If4()
	{
		__ractx.t1 = nil
		panic(_rafc4a99d4Return)
	}
}

var _rafc4a99d4Return = &struct{}{}
