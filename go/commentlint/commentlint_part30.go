package commentlint

func (__ractx *_rafd07cae2Ctx) _rafd07cae2Then7() {
	__ractx._rafd07cae2If8()
	{
		__ractx.t2 = __ractx.v3 + 1
		panic(_rafd07cae2Return)
	}
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2If5() {
	if __ractx._rafd07cae2Cond6() {
		__ractx._rafd07cae2Then7()
	}
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Step12() {
	__ractx.v3++
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Loop4() {
	__ractx._rafd07cae2If5()
	__ractx._rafd07cae2Step12()
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2For2() {
	for __ractx._rafd07cae2Cond3() {
		if _rafd07cae2RunLoop(1, func() {
			__ractx._rafd07cae2Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rafd07cae2Ctx) execute() {
	__ractx._rafd07cae2Step1()
	__ractx._rafd07cae2For2()
	{
		__ractx.t2 = len(__ractx.v0)
		panic(_rafd07cae2Return)
	}
}

var _rafd07cae2Return = &struct{}{}

type _rafd07cae2Loop struct {
	id        int
	breakLoop bool
}

func _rafd07cae2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafd07cae2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafd07cae2Return {
		panic(value)
	}
}
func _rafd07cae2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafd07cae2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafd07cae2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafd07cae2Loop)
	if !_rafd07cae2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafd07cae2LoopMatches(signal _rafd07cae2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafd07cae2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafd07cae2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
