package store

func (__ractx *_rae99794e4Ctx) _rae99794e4For5() {
	for __ractx._rae99794e4Cond6() {
		if _rae99794e4RunLoop(1, func() {
			__ractx._rae99794e4Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_rae99794e4Ctx) execute() {
	__ractx._rae99794e4Step1()
	__ractx._rae99794e4If2()
	{
		deferFn := __ractx.v3.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	{
		__ractx.v5 = *new([]searchUpdate)
	}
	__ractx._rae99794e4For5()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, __ractx.v3.Err()
		panic(_rae99794e4Return)
	}
}

var _rae99794e4Return = &struct{}{}

type _rae99794e4Loop struct {
	id        int
	breakLoop bool
}

func _rae99794e4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae99794e4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae99794e4Return {
		panic(value)
	}
}
func _rae99794e4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae99794e4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae99794e4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae99794e4Loop)
	if !_rae99794e4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae99794e4LoopMatches(signal _rae99794e4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae99794e4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae99794e4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
