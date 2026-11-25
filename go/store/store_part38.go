package store

func (__ractx *_raae57a9d0Ctx) execute() {
	__ractx._raae57a9d0If1()
	__ractx._raae57a9d0Step4()
	__ractx._raae57a9d0Step5()
	__ractx._raae57a9d0Step6()
	__ractx._raae57a9d0Range7()
	__ractx._raae57a9d0Step12()
	__ractx._raae57a9d0If13()
	{
		deferFn := __ractx.v7.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raae57a9d0For16()
	{
		__ractx.t2 = __ractx.v7.Err()
		panic(_raae57a9d0Return)
	}
}

var _raae57a9d0Return = &struct{}{}

type _raae57a9d0Loop struct {
	id        int
	breakLoop bool
}

func _raae57a9d0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raae57a9d0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raae57a9d0Return {
		panic(value)
	}
}
func _raae57a9d0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raae57a9d0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raae57a9d0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raae57a9d0Loop)
	if !_raae57a9d0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raae57a9d0LoopMatches(signal _raae57a9d0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raae57a9d0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raae57a9d0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) nextID() (result1 string, result2 error) {
	__ractx := &_raa7a6500dCtx{v0: s}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raa7a6500dRecoverReturn(value)
	}()
	defer func() {
		_raa7a6500dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
