package store

func (__ractx *_rac85f5bd3Ctx) execute() {
	__ractx._rac85f5bd3Step1()
	__ractx._rac85f5bd3If2()
	{
		deferFn := __ractx.v3.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	{
		__ractx.v5 = *new([]eventIDUpdate)
	}
	__ractx._rac85f5bd3For5()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, __ractx.v3.Err()
		panic(_rac85f5bd3Return)
	}
}

var _rac85f5bd3Return = &struct{}{}

type _rac85f5bd3Loop struct {
	id        int
	breakLoop bool
}

func _rac85f5bd3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac85f5bd3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac85f5bd3Return {
		panic(value)
	}
}
func _rac85f5bd3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac85f5bd3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac85f5bd3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac85f5bd3Loop)
	if !_rac85f5bd3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac85f5bd3LoopMatches(signal _rac85f5bd3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac85f5bd3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac85f5bd3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
