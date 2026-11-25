package commentlint

func (__ractx *_raf455fa3bCtx) _raf455fa3bLoop5() {
	__ractx._raf455fa3bIf6()
	__ractx._raf455fa3bStep26()
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bFor2() {
	__ractx._raf455fa3bInit3()
	for __ractx._raf455fa3bCond4() {
		if _raf455fa3bRunLoop(1, func() {
			__ractx._raf455fa3bLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_raf455fa3bCtx) execute() {
	__ractx._raf455fa3bStep1()
	__ractx._raf455fa3bFor2()
	{
		__ractx.t2 = __ractx.v3
		panic(_raf455fa3bReturn)
	}
}

var _raf455fa3bReturn = &struct{}{}

type _raf455fa3bLoop struct {
	id        int
	breakLoop bool
}

func _raf455fa3bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf455fa3bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf455fa3bReturn {
		panic(value)
	}
}
func _raf455fa3bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf455fa3bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf455fa3bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf455fa3bLoop)
	if !_raf455fa3bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf455fa3bLoopMatches(signal _raf455fa3bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf455fa3bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf455fa3bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanDafny(path string, data []byte) (result1 []Finding) {
	__ractx := &_ra25df3199Ctx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra25df3199RecoverReturn(value)
	}()
	defer func() {
		_ra25df3199RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
