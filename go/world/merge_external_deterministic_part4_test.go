package world

func (__ractx *_rab1119f8bCtx) execute() {
	__ractx._rab1119f8bStep1()
	__ractx._rab1119f8bRange2()
	__ractx._rab1119f8bStep10()
	__ractx._rab1119f8bIf11()
	__ractx._rab1119f8bIf15()
	__ractx._rab1119f8bIf20()
	__ractx._rab1119f8bIf25()
	__ractx._rab1119f8bIf30()
	__ractx._rab1119f8bIf35()
	__ractx._rab1119f8bStep40()
	__ractx._rab1119f8bIf41()
	__ractx._rab1119f8bStep45()
	__ractx._rab1119f8bIf46()
	__ractx._rab1119f8bStep50()
	__ractx._rab1119f8bIf51()
	__ractx._rab1119f8bIf55()
}

var _rab1119f8bReturn = &struct{}{}

type _rab1119f8bLoop struct {
	id        int
	breakLoop bool
}

func _rab1119f8bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab1119f8bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab1119f8bReturn {
		panic(value)
	}
}
func _rab1119f8bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab1119f8bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab1119f8bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab1119f8bLoop)
	if !_rab1119f8bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab1119f8bLoopMatches(signal _rab1119f8bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab1119f8bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab1119f8bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
