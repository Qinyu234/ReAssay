package bash

func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1If17() {
	if __ractx._rac9e7dcf1Cond18() {
		__ractx._rac9e7dcf1Then19()
	}
}
func (__ractx *_rac9e7dcf1Ctx) execute() {
	__ractx._rac9e7dcf1Step1()
	__ractx._rac9e7dcf1Range2()
	__ractx._rac9e7dcf1If9()
	__ractx._rac9e7dcf1If13()
	__ractx._rac9e7dcf1If17()
}

var _rac9e7dcf1Return = &struct{}{}

type _rac9e7dcf1Loop struct {
	id        int
	breakLoop bool
}

func _rac9e7dcf1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac9e7dcf1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac9e7dcf1Return {
		panic(value)
	}
}
func _rac9e7dcf1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac9e7dcf1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac9e7dcf1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac9e7dcf1Loop)
	if !_rac9e7dcf1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac9e7dcf1LoopMatches(signal _rac9e7dcf1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac9e7dcf1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac9e7dcf1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
