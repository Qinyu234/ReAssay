package bash

func (__ractx *_ra23763f82Ctx) _ra23763f82Step1() {
	__ractx.v3 = false
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Cond3() bool {
	return len(__ractx.v0) == 2 && __ractx.v0[0] == "-p"
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Step5() {
	__ractx.v3 = true
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Step6() {
	__ractx.v0 = __ractx.v0[1:]
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Then4() {
	__ractx._ra23763f82Step5()
	__ractx._ra23763f82Step6()
}
func (__ractx *_ra23763f82Ctx) _ra23763f82If2() {
	if __ractx._ra23763f82Cond3() {
		__ractx._ra23763f82Then4()
	}
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Step7() {
	__ractx.v4, __ractx.v5 = oneArg(__ractx.v0, "mkdir needs one path")
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra23763f82Ctx) _ra23763f82Then10() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v5
		panic(_ra23763f82Return)
	}
}
func (__ractx *_ra23763f82Ctx) _ra23763f82If8() {
	if __ractx._ra23763f82Cond9() {
		__ractx._ra23763f82Then10()
	}
}
func (__ractx *_ra23763f82Ctx) execute() {
	__ractx._ra23763f82Step1()
	__ractx._ra23763f82If2()
	__ractx._ra23763f82Step7()
	__ractx._ra23763f82If8()
	{
		__ractx.t1, __ractx.t2 = &step{kind: stepMkdir, path: __ractx.v4, parents: __ractx.v3}, nil
		panic(_ra23763f82Return)
	}
}

var _ra23763f82Return = &struct{}{}

type _ra23763f82Loop struct {
	id        int
	breakLoop bool
}

func _ra23763f82RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra23763f82RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra23763f82Return {
		panic(value)
	}
}
func _ra23763f82RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra23763f82RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra23763f82RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra23763f82Loop)
	if !_ra23763f82LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra23763f82LoopMatches(signal _ra23763f82Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
