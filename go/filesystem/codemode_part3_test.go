package filesystem

func (__ractx *_raa4e7c84cCtx) _raa4e7c84cCond40() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIfInit41() {
	__ractx.v9 = __ractx.v2.Verify()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cStep43() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cThen42() {
	__ractx._raa4e7c84cStep43()
}
func (__ractx *_raa4e7c84cCtx) _raa4e7c84cIf39() {
	__ractx._raa4e7c84cIfInit41()
	if __ractx._raa4e7c84cCond40() {
		__ractx._raa4e7c84cThen42()
	}
}
func (__ractx *_raa4e7c84cCtx) execute() {
	__ractx._raa4e7c84cStep1()
	__ractx._raa4e7c84cIf2()
	__ractx._raa4e7c84cStep6()
	__ractx._raa4e7c84cIf7()
	__ractx._raa4e7c84cIf11()
	__ractx._raa4e7c84cRange15()
	__ractx._raa4e7c84cIf22()
	__ractx._raa4e7c84cIf26()
	__ractx._raa4e7c84cStep30()
	__ractx._raa4e7c84cIf31()
	__ractx._raa4e7c84cIf35()
	__ractx._raa4e7c84cIf39()
}

var _raa4e7c84cReturn = &struct{}{}

type _raa4e7c84cLoop struct {
	id        int
	breakLoop bool
}

func _raa4e7c84cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa4e7c84cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa4e7c84cReturn {
		panic(value)
	}
}
func _raa4e7c84cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa4e7c84cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa4e7c84cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa4e7c84cLoop)
	if !_raa4e7c84cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa4e7c84cLoopMatches(signal _raa4e7c84cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa4e7c84cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa4e7c84cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
