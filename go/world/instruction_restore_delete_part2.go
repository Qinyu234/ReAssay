package world

func (__ractx *_rae62dea42Ctx) _rae62dea42Then16() {
	{
		__ractx.t4, __ractx.t5 = Op{}, __ractx.v7
		panic(_rae62dea42Return)
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42If14() {
	if __ractx._rae62dea42Cond15() {
		__ractx._rae62dea42Then16()
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Cond18() bool {
	return __ractx.v2 <= 1
}
func (__ractx *_rae62dea42Ctx) _rae62dea42Then19() {
	{
		__ractx.t4, __ractx.t5 = Op{Kind: KindSedRestore,
			Path: __ractx.v1, Pre: EncodeBlock(__ractx.v10), Hint: __ractx.v2}, nil
		panic(_rae62dea42Return)
	}
}
func (__ractx *_rae62dea42Ctx) _rae62dea42If17() {
	if __ractx._rae62dea42Cond18() {
		__ractx._rae62dea42Then19()
	}
}
func (__ractx *_rae62dea42Ctx) execute() {
	__ractx._rae62dea42Step1()
	__ractx._rae62dea42If2()
	__ractx._rae62dea42Step5()
	__ractx._rae62dea42If6()
	__ractx._rae62dea42Step9()
	__ractx._rae62dea42If10()
	__ractx._rae62dea42Step13()
	__ractx._rae62dea42If14()
	__ractx._rae62dea42If17()
	{
		__ractx.t4, __ractx.t5 = Op{Kind: KindSedRestore,
			Path: __ractx.v1, Pre: EncodeBlock(__ractx.v10),
			Anchor: EncodeAnchor(__ractx.v8.Lines[__ractx.v2-2], true), Hint: __ractx.v2}, nil
		panic(_rae62dea42Return)
	}
}

var _rae62dea42Return = &struct{}{}

type _rae62dea42Loop struct {
	id        int
	breakLoop bool
}

func _rae62dea42RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae62dea42RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae62dea42Return {
		panic(value)
	}
}
func _rae62dea42RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae62dea42RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae62dea42RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae62dea42Loop)
	if !_rae62dea42LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae62dea42LoopMatches(signal _rae62dea42Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae62dea42All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
