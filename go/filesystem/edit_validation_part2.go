package filesystem

func (__ractx *_radd5a01a1Ctx) execute() {
	__ractx._radd5a01a1Step1()
	__ractx._radd5a01a1If2()
	__ractx._radd5a01a1Step5()
	__ractx._radd5a01a1Switch6()
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, nil
		panic(_radd5a01a1Return)
	}
}

var _radd5a01a1Return = &struct{}{}

type _radd5a01a1Loop struct {
	id        int
	breakLoop bool
}

func _radd5a01a1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radd5a01a1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radd5a01a1Return {
		panic(value)
	}
}
func _radd5a01a1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radd5a01a1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radd5a01a1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radd5a01a1Loop)
	if !_radd5a01a1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radd5a01a1LoopMatches(signal _radd5a01a1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radd5a01a1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radd5a01a1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
