package world

func (__ractx *_rac1aa72f9Ctx) execute() {
	__ractx._rac1aa72f9If1()
	{
		__ractx.v3 = *new(Effect)
	}
	__ractx._rac1aa72f9If4()
	__ractx._rac1aa72f9If8()
	__ractx._rac1aa72f9If11()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_rac1aa72f9Return)
	}
}

var _rac1aa72f9Return = &struct{}{}

type _rac1aa72f9Loop struct {
	id        int
	breakLoop bool
}

func _rac1aa72f9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac1aa72f9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac1aa72f9Return {
		panic(value)
	}
}
func _rac1aa72f9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac1aa72f9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac1aa72f9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac1aa72f9Loop)
	if !_rac1aa72f9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac1aa72f9LoopMatches(signal _rac1aa72f9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac1aa72f9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac1aa72f9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
