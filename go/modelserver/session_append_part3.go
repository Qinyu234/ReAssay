package modelserver

import "strings"

type _rafc4a99d4Loop struct {
	id        int
	breakLoop bool
}

func _rafc4a99d4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafc4a99d4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafc4a99d4Return {
		panic(value)
	}
}
func _rafc4a99d4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafc4a99d4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafc4a99d4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafc4a99d4Loop)
	if !_rafc4a99d4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafc4a99d4LoopMatches(signal _rafc4a99d4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafc4a99d4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafc4a99d4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateReturn(event AppendEventRequest) (result1 error) {
	__ractx := &_raa6595eb2Ctx{v0: event}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa6595eb2RecoverReturn(value)
	}()
	defer func() {
		_raa6595eb2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa6595eb2Ctx struct {
	v0     AppendEventRequest
	t1     error
	defers []func()
}

func (__ractx *_raa6595eb2Ctx) _raa6595eb2Cond2() bool {
	return __ractx.v0.Dir != "in" || strings.TrimSpace(__ractx.v0.Content) == ""
}
func (__ractx *_raa6595eb2Ctx) _raa6595eb2Then3() {
	{
		__ractx.t1 = fail(errInvalid, "return events must be inbound and carry content")
		panic(_raa6595eb2Return)
	}
}
func (__ractx *_raa6595eb2Ctx) _raa6595eb2If1() {
	if __ractx._raa6595eb2Cond2() {
		__ractx._raa6595eb2Then3()
	}
}
func (__ractx *_raa6595eb2Ctx) _raa6595eb2Cond5() bool {
	return __ractx.v0.Read != nil && (__ractx.v0.Read.Path == "" || __ractx.v0.Read.Via == "")
}
func (__ractx *_raa6595eb2Ctx) _raa6595eb2Then6() {
	{
		__ractx.t1 = fail(errInvalid, "read receipts require path and via")
		panic(_raa6595eb2Return)
	}
}
