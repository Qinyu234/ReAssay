package world

func (__ractx *_rae776401bCtx) execute() {
	__ractx._rae776401bStep1()
	__ractx._rae776401bIf2()
	__ractx._rae776401bStep6()
	__ractx._rae776401bIf7()
	__ractx._rae776401bIf11()
	__ractx._rae776401bIf16()
	__ractx._rae776401bIf20()
	__ractx._rae776401bIf25()
	__ractx._rae776401bIf35()
}

var _rae776401bReturn = &struct{}{}

type _rae776401bLoop struct {
	id        int
	breakLoop bool
}

func _rae776401bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae776401bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae776401bReturn {
		panic(value)
	}
}
func _rae776401bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae776401bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae776401bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae776401bLoop)
	if !_rae776401bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae776401bLoopMatches(signal _rae776401bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae776401bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae776401bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
