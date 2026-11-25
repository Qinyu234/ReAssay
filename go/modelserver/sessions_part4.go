package modelserver

import "strconv"

func _rab40f9dd9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab40f9dd9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab40f9dd9Return {
		panic(value)
	}
}
func _rab40f9dd9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab40f9dd9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab40f9dd9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab40f9dd9Loop)
	if !_rab40f9dd9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab40f9dd9LoopMatches(signal _rab40f9dd9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab40f9dd9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab40f9dd9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func searchLimit(raw string) (result1 int, result2 error) {
	__ractx := &_ra9ffc20a3Ctx{v0: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra9ffc20a3RecoverReturn(value)
	}()
	defer func() {
		_ra9ffc20a3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9ffc20a3Ctx struct {
	v0     string
	t1     int
	t2     error
	v3     int
	v4     error
	defers []func()
}

func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3Then3() {
	{
		__ractx.t1, __ractx.t2 = 50, nil
		panic(_ra9ffc20a3Return)
	}
}
func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3If1() {
	if __ractx._ra9ffc20a3Cond2() {
		__ractx._ra9ffc20a3Then3()
	}
}
func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3Step4() {
	__ractx.v3, __ractx.v4 = strconv.Atoi(__ractx.v0)
}
func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3Cond6() bool {
	return __ractx.v4 != nil || __ractx.v3 <= 0
}
