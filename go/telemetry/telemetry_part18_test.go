package telemetry

func (__ractx *_ra4cba08beCtx) _ra4cba08beRange60() {
	__ractx._ra4cba08beRangeValue61()
	for _, __ractx.v20 = range __ractx.t23 {
		if _ra4cba08beRunLoop(1, func() {
			__ractx._ra4cba08beLoop62()
		}) {
			return
		}
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond69() bool {
	return len(__ractx.v11) != 2 || len(__ractx.v12) != 1
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep71() {
	__ractx.v0.Fatalf("span count A=%d B=%d, want 2/1", len(__ractx.v11), len(__ractx.v12))
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen70() {
	__ractx._ra4cba08beStep71()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf68() {
	if __ractx._ra4cba08beCond69() {
		__ractx._ra4cba08beThen70()
	}
}
func (__ractx *_ra4cba08beCtx) execute() {
	__ractx._ra4cba08beStep1()
	__ractx._ra4cba08beIf2()
	__ractx._ra4cba08beStep6()
	__ractx._ra4cba08beIf7()
	__ractx._ra4cba08beStep11()
	__ractx._ra4cba08beStep12()
	__ractx._ra4cba08beStep13()
	__ractx._ra4cba08beStep14()
	__ractx._ra4cba08beIf15()
	__ractx._ra4cba08beIf19()
	__ractx._ra4cba08beStep24()
	__ractx._ra4cba08beStep25()
	__ractx._ra4cba08beIf26()
	__ractx._ra4cba08beIf31()
	__ractx._ra4cba08beStep36()
	__ractx._ra4cba08beStep37()
	__ractx._ra4cba08beStep38()
	__ractx._ra4cba08beIf39()
	__ractx._ra4cba08beStep43()
	__ractx._ra4cba08beIf44()
	__ractx._ra4cba08beStep48()
	__ractx._ra4cba08beStep49()
	__ractx._ra4cba08beIf50()
	__ractx._ra4cba08beIf55()
	__ractx._ra4cba08beRange60()
	__ractx._ra4cba08beIf68()
}

var _ra4cba08beReturn = &struct{}{}

type _ra4cba08beLoop struct {
	id        int
	breakLoop bool
}

func _ra4cba08beRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4cba08beRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4cba08beReturn {
		panic(value)
	}
}
func _ra4cba08beRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4cba08beRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4cba08beRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4cba08beLoop)
	if !_ra4cba08beLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4cba08beLoopMatches(signal _ra4cba08beLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
