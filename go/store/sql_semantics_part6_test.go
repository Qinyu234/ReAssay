package store

func (__ractx *_raa5f54f93Ctx) _raa5f54f93Cond20() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step22() {
	__ractx.v0.Fatalf("read %d events", len(__ractx.v7))
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Then21() {
	__ractx._raa5f54f93Step22()
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93If19() {
	if __ractx._raa5f54f93Cond20() {
		__ractx._raa5f54f93Then21()
	}
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Cond24() bool {
	return __ractx.v7[0].Content != __ractx.v2
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step26() {
	__ractx.v0.Fatalf("content was changed: stored %d bytes, read %d bytes", len(__ractx.v2), len(__ractx.v7[0].Content))
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Then25() {
	__ractx._raa5f54f93Step26()
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93If23() {
	if __ractx._raa5f54f93Cond24() {
		__ractx._raa5f54f93Then25()
	}
}
func (__ractx *_raa5f54f93Ctx) execute() {
	__ractx._raa5f54f93Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raa5f54f93Step2()
	__ractx._raa5f54f93Step3()
	__ractx._raa5f54f93If4()
	__ractx._raa5f54f93If8()
	__ractx._raa5f54f93Step13()
	__ractx._raa5f54f93If14()
	__ractx._raa5f54f93Step18()
	__ractx._raa5f54f93If19()
	__ractx._raa5f54f93If23()
}

var _raa5f54f93Return = &struct{}{}

type _raa5f54f93Loop struct {
	id        int
	breakLoop bool
}

func _raa5f54f93RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa5f54f93RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa5f54f93Return {
		panic(value)
	}
}
func _raa5f54f93RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa5f54f93RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa5f54f93RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa5f54f93Loop)
	if !_raa5f54f93LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa5f54f93LoopMatches(signal _raa5f54f93Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
