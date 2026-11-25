package modelserver

import "reassay/store"

func (__ractx *_rac566af72Ctx) _rac566af72If10() {
	if __ractx._rac566af72Cond11() {
		__ractx._rac566af72Then12()
	}
}
func (__ractx *_rac566af72Ctx) execute() {
	__ractx._rac566af72Step1()
	__ractx._rac566af72Range2()
	__ractx._rac566af72If6()
	__ractx._rac566af72If10()
	{
		__ractx.t1 = __ractx.v2
		panic(_rac566af72Return)
	}
}

var _rac566af72Return = &struct{}{}

type _rac566af72Loop struct {
	id        int
	breakLoop bool
}

func _rac566af72RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac566af72RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac566af72Return {
		panic(value)
	}
}
func _rac566af72RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac566af72RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac566af72RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac566af72Loop)
	if !_rac566af72LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac566af72LoopMatches(signal _rac566af72Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac566af72All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac566af72Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func sessionMessages(session *store.Session) (result1 []Message) {
	__ractx := &_rafdf2adcaCtx{v0: session}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafdf2adcaRecoverReturn(value)
	}()
	defer func() {
		_rafdf2adcaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafdf2adcaCtx struct {
	v0     *store.Session
	t1     []Message
	v2     []Message
	v3     store.Event
	v4     Message
	v5     store.ToolCall
	defers []func()
	t7     []store.Event
	t8     []store.ToolCall
}

func (__ractx *_rafdf2adcaCtx) _rafdf2adcaStep1() {
	__ractx.v2 = make([]Message, 0, len(__ractx.v0.Events))
}
