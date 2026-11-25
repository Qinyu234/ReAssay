package world

func (__ractx *_raff28f11cCtx) _raff28f11cIf22() {
	if __ractx._raff28f11cCond23() {
		__ractx._raff28f11cThen24()
	}
}
func (__ractx *_raff28f11cCtx) execute() {
	__ractx._raff28f11cStep1()
	__ractx._raff28f11cIf2()
	__ractx._raff28f11cIf6()
	__ractx._raff28f11cStep11()
	__ractx._raff28f11cIf12()
	__ractx._raff28f11cIf16()
	__ractx._raff28f11cStep21()
	__ractx._raff28f11cIf22()
}

var _raff28f11cReturn = &struct{}{}

type _raff28f11cLoop struct {
	id        int
	breakLoop bool
}

func _raff28f11cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raff28f11cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raff28f11cReturn {
		panic(value)
	}
}
func _raff28f11cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raff28f11cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raff28f11cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raff28f11cLoop)
	if !_raff28f11cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raff28f11cLoopMatches(signal _raff28f11cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raff28f11cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raff28f11cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
