package modelserver

import "reassay/store"

func _rab8d8eb71RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab8d8eb71Return {
		panic(value)
	}
}
func _rab8d8eb71RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab8d8eb71RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab8d8eb71RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab8d8eb71Loop)
	if !_rab8d8eb71LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab8d8eb71LoopMatches(signal _rab8d8eb71Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab8d8eb71All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab8d8eb71Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func prepareAppend(requests []AppendEventRequest) (result1 []store.Event, result2 error) {
	__ractx := &_ra7f71cff8Ctx{v0: requests}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra7f71cff8RecoverReturn(value)
	}()
	defer func() {
		_ra7f71cff8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7f71cff8Ctx struct {
	v0     []AppendEventRequest
	t1     []store.Event
	t2     error
	v3     []store.Event
	v4     AppendEventRequest
	v5     error
	defers []func()
	t7     []AppendEventRequest
}

func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Cond2() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Then3() {
	{
		__ractx.t1, __ractx.t2 = nil, fail(errInvalid, "events must not be empty")
		panic(_ra7f71cff8Return)
	}
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8If1() {
	if __ractx._ra7f71cff8Cond2() {
		__ractx._ra7f71cff8Then3()
	}
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Step4() {
	__ractx.v3 = make([]store.Event, 0, len(__ractx.v0))
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8RangeValue6() {
	__ractx.t7 = __ractx.v0
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8IfInit10() {
	__ractx.v5 = validateAppend(__ractx.v4)
}
