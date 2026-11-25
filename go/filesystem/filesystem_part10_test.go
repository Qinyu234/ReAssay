package filesystem

func (__ractx *_rafa72566dCtx) _rafa72566dIf7() {
	__ractx._rafa72566dIfInit9()
	if __ractx._rafa72566dCond8() {
		__ractx._rafa72566dThen10()
	}
}
func (__ractx *_rafa72566dCtx) _rafa72566dStep12() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "cat a.txt || echo nope > second.txt")
}
func (__ractx *_rafa72566dCtx) _rafa72566dCond14() bool {
	return len(__ractx.v3.Atoms) != 2 || !__ractx.v3.Atoms[1].Skipped
}
func (__ractx *_rafa72566dCtx) _rafa72566dStep16() {
	__ractx.v0.Fatalf("atoms = %+v", __ractx.v3.Atoms)
}
func (__ractx *_rafa72566dCtx) _rafa72566dThen15() {
	__ractx._rafa72566dStep16()
}
func (__ractx *_rafa72566dCtx) _rafa72566dIf13() {
	if __ractx._rafa72566dCond14() {
		__ractx._rafa72566dThen15()
	}
}
func (__ractx *_rafa72566dCtx) _rafa72566dCond18() bool {
	return __ractx.v5
}
func (__ractx *_rafa72566dCtx) _rafa72566dIfInit19() {
	__ractx.v5, _ = __ractx.v2.ExistsFile("second.txt")
}
func (__ractx *_rafa72566dCtx) _rafa72566dStep21() {
	__ractx.v0.Fatal("|| ran after a success")
}
func (__ractx *_rafa72566dCtx) _rafa72566dThen20() {
	__ractx._rafa72566dStep21()
}
func (__ractx *_rafa72566dCtx) _rafa72566dIf17() {
	__ractx._rafa72566dIfInit19()
	if __ractx._rafa72566dCond18() {
		__ractx._rafa72566dThen20()
	}
}
func (__ractx *_rafa72566dCtx) execute() {
	__ractx._rafa72566dStep1()
	__ractx._rafa72566dStep2()
	__ractx._rafa72566dIf3()
	__ractx._rafa72566dIf7()
	__ractx._rafa72566dStep12()
	__ractx._rafa72566dIf13()
	__ractx._rafa72566dIf17()
}

var _rafa72566dReturn = &struct{}{}

type _rafa72566dLoop struct {
	id        int
	breakLoop bool
}

func _rafa72566dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafa72566dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafa72566dReturn {
		panic(value)
	}
}
func _rafa72566dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafa72566dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafa72566dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafa72566dLoop)
	if !_rafa72566dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafa72566dLoopMatches(signal _rafa72566dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
