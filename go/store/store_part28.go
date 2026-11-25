package store

func (__ractx *_raf34a452cCtx) execute() {
	__ractx._raf34a452cStep1()
	__ractx._raf34a452cIf2()
	__ractx._raf34a452cIf5()
	__ractx._raf34a452cIf8()
	__ractx._raf34a452cIf12()
	__ractx._raf34a452cStep16()
	__ractx._raf34a452cStep17()
	__ractx._raf34a452cIf18()
	{
		deferFn := __ractx.v6.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	{
		__ractx.v8 = *new([]*Session)
	}
	__ractx._raf34a452cFor21()
	__ractx._raf34a452cIf29()
	__ractx._raf34a452cIf33()
	{
		__ractx.t3, __ractx.t4 = __ractx.v8, nil
		panic(_raf34a452cReturn)
	}
}

var _raf34a452cReturn = &struct{}{}

type _raf34a452cLoop struct {
	id        int
	breakLoop bool
}

func _raf34a452cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf34a452cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf34a452cReturn {
		panic(value)
	}
}
func _raf34a452cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf34a452cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf34a452cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf34a452cLoop)
	if !_raf34a452cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf34a452cLoopMatches(signal _raf34a452cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf34a452cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf34a452cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Append(session *Session, events ...Event) (result1 error) {
	__ractx := &_ra5c93bbf3Ctx{v0: s, v1: session, v2: events}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra5c93bbf3RecoverReturn(value)
	}()
	defer func() {
		_ra5c93bbf3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
