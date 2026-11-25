package commentlint

func (__ractx *_rab2a2a417Ctx) _rab2a2a417Then29() {
	panic(_rab2a2a417Loop{id: 1, breakLoop: true})
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417If27() {
	if __ractx._rab2a2a417Cond28() {
		__ractx._rab2a2a417Then29()
	}
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step30() {
	__ractx.v5 = __ractx.v6 + 1
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step31() {
	__ractx.v4++
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Loop6() {
	__ractx._rab2a2a417Step7()
	__ractx._rab2a2a417For8()
	__ractx._rab2a2a417Step12()
	__ractx._rab2a2a417If13()
	__ractx._rab2a2a417Step17()
	__ractx._rab2a2a417Step18()
	__ractx._rab2a2a417Range19()
	__ractx._rab2a2a417If27()
	__ractx._rab2a2a417Step30()
	__ractx._rab2a2a417Step31()
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417For4() {
	for __ractx._rab2a2a417Cond5() {
		if _rab2a2a417RunLoop(1, func() {
			__ractx._rab2a2a417Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_rab2a2a417Ctx) execute() {
	__ractx._rab2a2a417Step1()
	__ractx._rab2a2a417Step2()
	__ractx._rab2a2a417Step3()
	__ractx._rab2a2a417For4()
	{
		__ractx.t2 = __ractx.v3
		panic(_rab2a2a417Return)
	}
}

var _rab2a2a417Return = &struct{}{}

type _rab2a2a417Loop struct {
	id        int
	breakLoop bool
}

func _rab2a2a417RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab2a2a417RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab2a2a417Return {
		panic(value)
	}
}
func _rab2a2a417RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab2a2a417RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab2a2a417RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab2a2a417Loop)
	if !_rab2a2a417LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab2a2a417LoopMatches(signal _rab2a2a417Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab2a2a417All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
