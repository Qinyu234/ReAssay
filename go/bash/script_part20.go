package bash

func (__ractx *_raef701ec4Ctx) _raef701ec4Case4() bool {
	return __ractx.t4 == Or
}
func (__ractx *_raef701ec4Ctx) _raef701ec4CaseBody5() {
	{
		__ractx.t1, __ractx.t2 = OpOr, true
		panic(_raef701ec4Return)
	}
}
func (__ractx *_raef701ec4Ctx) _raef701ec4Case6() bool {
	return __ractx.t4 == Semi
}
func (__ractx *_raef701ec4Ctx) _raef701ec4CaseBody7() {
	{
		__ractx.t1, __ractx.t2 = OpSeq, true
		panic(_raef701ec4Return)
	}
}
func (__ractx *_raef701ec4Ctx) _raef701ec4SwitchEnd8() {
}
func (__ractx *_raef701ec4Ctx) _raef701ec4Case9() {
	if __ractx._raef701ec4Case6() {
		__ractx._raef701ec4CaseBody7()
		return
	} else {
		__ractx._raef701ec4SwitchEnd8()
	}
}
func (__ractx *_raef701ec4Ctx) _raef701ec4Case10() {
	if __ractx._raef701ec4Case4() {
		__ractx._raef701ec4CaseBody5()
		return
	} else {
		__ractx._raef701ec4Case9()
	}
}
func (__ractx *_raef701ec4Ctx) _raef701ec4Case11() {
	if __ractx._raef701ec4Case2() {
		__ractx._raef701ec4CaseBody3()
		return
	} else {
		__ractx._raef701ec4Case10()
	}
}
func (__ractx *_raef701ec4Ctx) _raef701ec4Switch1() {
	__ractx.t4 = __ractx.v0
	__ractx._raef701ec4Case11()
}
func (__ractx *_raef701ec4Ctx) execute() {
	__ractx._raef701ec4Switch1()
	{
		__ractx.t1, __ractx.t2 = OpStart, false
		panic(_raef701ec4Return)
	}
}

var _raef701ec4Return = &struct{}{}

type _raef701ec4Loop struct {
	id        int
	breakLoop bool
}

func _raef701ec4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raef701ec4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raef701ec4Return {
		panic(value)
	}
}
func _raef701ec4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raef701ec4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raef701ec4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raef701ec4Loop)
	if !_raef701ec4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
