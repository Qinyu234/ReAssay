package bash

func (__ractx *_ra51b28c16Ctx) _ra51b28c16If17() {
	if __ractx._ra51b28c16Cond18() {
		__ractx._ra51b28c16Then19()
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Step20() {
	__ractx.v8.redirect = __ractx.v4
	__ractx.v8.appendTo = __ractx.v5
}
func (__ractx *_ra51b28c16Ctx) execute() {
	__ractx._ra51b28c16Step1()
	__ractx._ra51b28c16If2()
	{
		__ractx.v8 = *new(*step)
	}
	__ractx._ra51b28c16If5()
	__ractx._ra51b28c16If11()
	__ractx._ra51b28c16If14()
	__ractx._ra51b28c16If17()
	__ractx._ra51b28c16Step20()
	{
		__ractx.t1, __ractx.t2 = __ractx.v8, nil
		panic(_ra51b28c16Return)
	}
}

var _ra51b28c16Return = &struct{}{}

type _ra51b28c16Loop struct {
	id        int
	breakLoop bool
}

func _ra51b28c16RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra51b28c16RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra51b28c16Return {
		panic(value)
	}
}
func _ra51b28c16RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra51b28c16RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra51b28c16RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra51b28c16Loop)
	if !_ra51b28c16LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra51b28c16LoopMatches(signal _ra51b28c16Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra51b28c16All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra51b28c16Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
