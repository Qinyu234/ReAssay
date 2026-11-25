package bash

func (__ractx *_raab560538Ctx) _raab560538If5() {
	if __ractx._raab560538Cond6() {
		__ractx._raab560538Then7()
	}
}
func (__ractx *_raab560538Ctx) _raab560538Cond20() bool {
	return len(__ractx.v1) == 0 || !segmentMatch(__ractx.v3, __ractx.v1[0])
}
func (__ractx *_raab560538Ctx) _raab560538Then21() {
	{
		__ractx.t2 = false
		panic(_raab560538Return)
	}
}
func (__ractx *_raab560538Ctx) _raab560538If19() {
	if __ractx._raab560538Cond20() {
		__ractx._raab560538Then21()
	}
}
func (__ractx *_raab560538Ctx) _raab560538Step22() {
	__ractx.v0, __ractx.v1 = __ractx.v0[1:], __ractx.v1[1:]
}
func (__ractx *_raab560538Ctx) _raab560538Loop3() {
	__ractx._raab560538Step4()
	__ractx._raab560538If5()
	__ractx._raab560538If19()
	__ractx._raab560538Step22()
}
func (__ractx *_raab560538Ctx) _raab560538For1() {
	for __ractx._raab560538Cond2() {
		if _raab560538RunLoop(1, func() {
			__ractx._raab560538Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raab560538Ctx) execute() {
	__ractx._raab560538For1()
	{
		__ractx.t2 = len(__ractx.v1) == 0
		panic(_raab560538Return)
	}
}

var _raab560538Return = &struct{}{}

type _raab560538Loop struct {
	id        int
	breakLoop bool
}

func _raab560538RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raab560538RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raab560538Return {
		panic(value)
	}
}
func _raab560538RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raab560538RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raab560538RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raab560538Loop)
	if !_raab560538LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raab560538LoopMatches(signal _raab560538Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raab560538All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
