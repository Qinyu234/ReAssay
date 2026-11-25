package filesystem

func (__ractx *_race9fa744Ctx) _race9fa744Then9() {
	__ractx._race9fa744Step10()
}
func (__ractx *_race9fa744Ctx) _race9fa744If7() {
	if __ractx._race9fa744Cond8() {
		__ractx._race9fa744Then9()
	}
}
func (__ractx *_race9fa744Ctx) _race9fa744Cond12() bool {
	return _raAny(func() bool {
		return __ractx.v3.Seq != 0
	}, func() bool {
		return __ractx.v3.Group != ""
	}, func() bool {
		return len(__ractx.v3.Atoms) != 0
	})
}
func (__ractx *_race9fa744Ctx) _race9fa744Step14() {
	__ractx.v0.Fatalf("read must not have a chain pointer: %+v", __ractx.v3)
}
func (__ractx *_race9fa744Ctx) _race9fa744Then13() {
	__ractx._race9fa744Step14()
}
func (__ractx *_race9fa744Ctx) _race9fa744If11() {
	if __ractx._race9fa744Cond12() {
		__ractx._race9fa744Then13()
	}
}
func (__ractx *_race9fa744Ctx) _race9fa744Cond16() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_race9fa744Ctx) _race9fa744IfInit17() {
	__ractx.v4, _ = __ractx.v2.Records()
}
func (__ractx *_race9fa744Ctx) _race9fa744Step19() {
	__ractx.v0.Fatalf("read entered the chain: %d records", len(__ractx.v4))
}
func (__ractx *_race9fa744Ctx) _race9fa744Then18() {
	__ractx._race9fa744Step19()
}
func (__ractx *_race9fa744Ctx) _race9fa744If15() {
	__ractx._race9fa744IfInit17()
	if __ractx._race9fa744Cond16() {
		__ractx._race9fa744Then18()
	}
}
func (__ractx *_race9fa744Ctx) execute() {
	__ractx._race9fa744Step1()
	__ractx._race9fa744Step2()
	__ractx._race9fa744If3()
	__ractx._race9fa744If7()
	__ractx._race9fa744If11()
	__ractx._race9fa744If15()
}

var _race9fa744Return = &struct{}{}

type _race9fa744Loop struct {
	id        int
	breakLoop bool
}

func _race9fa744RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _race9fa744RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _race9fa744Return {
		panic(value)
	}
}
func _race9fa744RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _race9fa744RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _race9fa744RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_race9fa744Loop)
	if !_race9fa744LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _race9fa744LoopMatches(signal _race9fa744Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
