package bash

func (__ractx *_rab5f0f485Ctx) _rab5f0f485If13() {
	if __ractx._rab5f0f485Cond14() {
		__ractx._rab5f0f485Then15()
	}
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Loop4() {
	__ractx._rab5f0f485If5()
	__ractx._rab5f0f485If9()
	__ractx._rab5f0f485If13()
	{
		__ractx.t2 = false
		panic(_rab5f0f485Return)
	}
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485For2() {
	for __ractx._rab5f0f485Cond3() {
		if _rab5f0f485RunLoop(1, func() {
			__ractx._rab5f0f485Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Cond20() bool {
	return __ractx.v5 < len(__ractx.v0) && __ractx.v0[__ractx.v5] == '*'
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Step22() {
	__ractx.v5++
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485Loop21() {
	__ractx._rab5f0f485Step22()
}
func (__ractx *_rab5f0f485Ctx) _rab5f0f485For19() {
	for __ractx._rab5f0f485Cond20() {
		if _rab5f0f485RunLoop(2, func() {
			__ractx._rab5f0f485Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_rab5f0f485Ctx) execute() {
	{
		__ractx.v3 = *new(int)
		__ractx.v4 = *new(int)
	}
	__ractx._rab5f0f485Step1()
	__ractx._rab5f0f485For2()
	__ractx._rab5f0f485For19()
	{
		__ractx.t2 = __ractx.v5 == len(__ractx.v0)
		panic(_rab5f0f485Return)
	}
}

var _rab5f0f485Return = &struct{}{}

type _rab5f0f485Loop struct {
	id        int
	breakLoop bool
}

func _rab5f0f485RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab5f0f485RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab5f0f485Return {
		panic(value)
	}
}
func _rab5f0f485RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab5f0f485RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab5f0f485RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab5f0f485Loop)
	if !_rab5f0f485LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab5f0f485LoopMatches(signal _rab5f0f485Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
