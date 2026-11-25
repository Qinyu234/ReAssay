package world

func (__ractx *_ra5c43ed88Ctx) execute() {
	__ractx._ra5c43ed88If1()
	__ractx._ra5c43ed88If4()
	__ractx._ra5c43ed88Step7()
	__ractx._ra5c43ed88If8()
	__ractx._ra5c43ed88If11()
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = __ractx.v4, true, nil
		panic(_ra5c43ed88Return)
	}
}

var _ra5c43ed88Return = &struct{}{}

type _ra5c43ed88Loop struct {
	id        int
	breakLoop bool
}

func _ra5c43ed88RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5c43ed88RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5c43ed88Return {
		panic(value)
	}
}
func _ra5c43ed88RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5c43ed88RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5c43ed88RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5c43ed88Loop)
	if !_ra5c43ed88LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5c43ed88LoopMatches(signal _ra5c43ed88Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5c43ed88All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5c43ed88Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
