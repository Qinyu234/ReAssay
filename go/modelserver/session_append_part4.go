package modelserver

import "reassay/store"

func (__ractx *_raa6595eb2Ctx) _raa6595eb2If4() {
	if __ractx._raa6595eb2Cond5() {
		__ractx._raa6595eb2Then6()
	}
}
func (__ractx *_raa6595eb2Ctx) execute() {
	__ractx._raa6595eb2If1()
	__ractx._raa6595eb2If4()
	{
		__ractx.t1 = nil
		panic(_raa6595eb2Return)
	}
}

var _raa6595eb2Return = &struct{}{}

type _raa6595eb2Loop struct {
	id        int
	breakLoop bool
}

func _raa6595eb2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa6595eb2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa6595eb2Return {
		panic(value)
	}
}
func _raa6595eb2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa6595eb2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa6595eb2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa6595eb2Loop)
	if !_raa6595eb2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa6595eb2LoopMatches(signal _raa6595eb2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa6595eb2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa6595eb2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func appendEventOnce(st *store.Store, session *store.Session, event store.Event) (result1 error) {
	__ractx := &_ra31c94ff4Ctx{v0: st, v1: session, v2: event}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra31c94ff4RecoverReturn(value)
	}()
	defer func() {
		_ra31c94ff4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra31c94ff4Ctx struct {
	v0     *store.Store
	v1     *store.Session
	v2     store.Event
	t3     error
	v4     store.Event
	defers []func()
	t6     []store.Event
}

func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4RangeValue2() {
	__ractx.t6 = __ractx.v1.Events
}
