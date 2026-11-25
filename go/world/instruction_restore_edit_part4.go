package world

func (__ractx *_rae544119cCtx) _rae544119cIf10() {
	if __ractx._rae544119cCond11() {
		__ractx._rae544119cThen12()
	}
}
func (__ractx *_rae544119cCtx) execute() {
	__ractx._rae544119cStep1()
	__ractx._rae544119cIf2()
	__ractx._rae544119cIf5()
	__ractx._rae544119cStep9()
	__ractx._rae544119cIf10()
	{
		__ractx.t4, __ractx.t5 = Op{Kind: KindSedRestore,
			Path: __ractx.v1, Post: EncodeBlock(__ractx.v9), Hint: __ractx.v2 + 1}, nil
		panic(_rae544119cReturn)
	}
}

var _rae544119cReturn = &struct{}{}

type _rae544119cLoop struct {
	id        int
	breakLoop bool
}

func _rae544119cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae544119cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae544119cReturn {
		panic(value)
	}
}
func _rae544119cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae544119cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae544119cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae544119cLoop)
	if !_rae544119cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae544119cLoopMatches(signal _rae544119cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae544119cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae544119cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
