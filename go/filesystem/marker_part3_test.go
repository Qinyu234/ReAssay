package filesystem

func (__ractx *_rad5541946Ctx) _rad5541946Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
	runScript(__ractx.v0, __ractx.v1, "echo hi > a.txt")
	noInterrupt(__ractx.v0, __ractx.v2, "bash succeeded")
}
func (__ractx *_rad5541946Ctx) _rad5541946Cond3() bool {
	return __ractx.v3.Err == nil && __ractx.v3.Exit == 0
}
func (__ractx *_rad5541946Ctx) _rad5541946IfInit4() {
	__ractx.v3 = __ractx.v1.Run(__ractx.v0.Context(), "echo hi > nope/b.txt", "")
}
func (__ractx *_rad5541946Ctx) _rad5541946Step6() {
	__ractx.v0.Fatal("should fail when the parent directory is missing")
}
func (__ractx *_rad5541946Ctx) _rad5541946Then5() {
	__ractx._rad5541946Step6()
}
func (__ractx *_rad5541946Ctx) _rad5541946If2() {
	__ractx._rad5541946IfInit4()
	if __ractx._rad5541946Cond3() {
		__ractx._rad5541946Then5()
	}
}
func (__ractx *_rad5541946Ctx) _rad5541946Step7() {
	noInterrupt(__ractx.v0, __ractx.v2, "bash failed without changes")
	runScript(__ractx.v0, __ractx.v1, "echo two > a.txt")
}
func (__ractx *_rad5541946Ctx) _rad5541946Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad5541946Ctx) _rad5541946IfInit10() {
	_, __ractx.v4 = __ractx.v2.Undo(__ractx.v1.world)
}
func (__ractx *_rad5541946Ctx) _rad5541946Step12() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v4)
}
func (__ractx *_rad5541946Ctx) _rad5541946Then11() {
	__ractx._rad5541946Step12()
}
func (__ractx *_rad5541946Ctx) _rad5541946If8() {
	__ractx._rad5541946IfInit10()
	if __ractx._rad5541946Cond9() {
		__ractx._rad5541946Then11()
	}
}
func (__ractx *_rad5541946Ctx) _rad5541946Step13() {
	noInterrupt(__ractx.v0, __ractx.v2, "undo succeeded")
}
func (__ractx *_rad5541946Ctx) execute() {
	__ractx._rad5541946Step1()
	__ractx._rad5541946If2()
	__ractx._rad5541946Step7()
	__ractx._rad5541946If8()
	__ractx._rad5541946Step13()
}

var _rad5541946Return = &struct{}{}

type _rad5541946Loop struct {
	id        int
	breakLoop bool
}

func _rad5541946RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad5541946RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad5541946Return {
		panic(value)
	}
}
func _rad5541946RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad5541946RecoverLoop(id, recover())
	}()
	fn()
	return
}
