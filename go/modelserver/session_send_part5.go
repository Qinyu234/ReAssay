package modelserver

import "reassay/store"

func _ra96908a7cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra96908a7cLoop)
	if !_ra96908a7cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra96908a7cLoopMatches(signal _ra96908a7cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra96908a7cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra96908a7cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) sessionContext(session *store.Session, chat ChatRequest) (result1 string, result2 error) {
	__ractx := &_ra42bc189aCtx{v0: s, v1: session, v2: chat}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra42bc189aRecoverReturn(value)
	}()
	defer func() {
		_ra42bc189aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra42bc189aCtx struct {
	v0     *Server
	v1     *store.Session
	v2     ChatRequest
	t3     string
	t4     error
	v5     string
	v6     error
	v7     string
	v8     store.Event
	v9     string
	v10    error
	defers []func()
	t12    []store.Event
}

func (__ractx *_ra42bc189aCtx) _ra42bc189aStep1() {
	__ractx.v5, __ractx.v6 = prefixDigest(__ractx.v2.System, __ractx.v2.Tools)
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aCond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aThen4() {
	{
		__ractx.t3, __ractx.t4 = "", __ractx.v6
		panic(_ra42bc189aReturn)
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aIf2() {
	if __ractx._ra42bc189aCond3() {
		__ractx._ra42bc189aThen4()
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aStep5() {
	__ractx.v7 = __ractx.v2.ID + ":context"
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aRangeValue7() {
	__ractx.t12 = __ractx.v1.Events
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aCond10() bool {
	return __ractx.v8.PrefixDigest != "" && __ractx.v8.PrefixDigest != __ractx.v5
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aThen11() {
	{
		__ractx.t3, __ractx.t4 = "", fail(errConflict, "session prefix changed")
		panic(_ra42bc189aReturn)
	}
}
