package persona

func (__ractx *_rab1d27861Ctx) execute() {
	__ractx._rab1d27861If1()
	__ractx._rab1d27861If5()
	__ractx._rab1d27861Step8()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rab1d27861Step9()
	__ractx._rab1d27861If10()
	__ractx._rab1d27861If22()
	__ractx._rab1d27861Step25()
	__ractx._rab1d27861Step26()
	__ractx._rab1d27861If27()
	{
		__ractx.t3, __ractx.t4 = cloneSkill(__ractx.v9), nil
		panic(_rab1d27861Return)
	}
}

var _rab1d27861Return = &struct{}{}

type _rab1d27861Loop struct {
	id        int
	breakLoop bool
}

func _rab1d27861RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab1d27861RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab1d27861Return {
		panic(value)
	}
}
func _rab1d27861RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab1d27861RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab1d27861RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab1d27861Loop)
	if !_rab1d27861LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab1d27861LoopMatches(signal _rab1d27861Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab1d27861All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab1d27861Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
