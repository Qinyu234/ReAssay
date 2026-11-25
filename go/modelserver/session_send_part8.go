package modelserver

func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00If2() {
	if __ractx._ra8f53ae00Cond3() {
		__ractx._ra8f53ae00Then4()
	}
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Cond6() bool {
	return __ractx.v7.replay != nil
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Then7() {
	{
		__ractx.t5, __ractx.t6 = __ractx.v0.replaySession(__ractx.v2, __ractx.v3.ID, __ractx.v7.replay)
		panic(_ra8f53ae00Return)
	}
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00If5() {
	if __ractx._ra8f53ae00Cond6() {
		__ractx._ra8f53ae00Then7()
	}
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Cond9() bool {
	return !__ractx.v7.leader
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Step11() {
	__ractx.v9, __ractx.v10 = waitFlight(__ractx.v1, __ractx.v7.pending)
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Cond13() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Then14() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v10
		panic(_ra8f53ae00Return)
	}
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00If12() {
	if __ractx._ra8f53ae00Cond13() {
		__ractx._ra8f53ae00Then14()
	}
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Then10() {
	__ractx._ra8f53ae00Step11()
	__ractx._ra8f53ae00If12()
	{
		__ractx.t5, __ractx.t6 = __ractx.v0.replaySession(__ractx.v2, __ractx.v3.ID, __ractx.v9)
		panic(_ra8f53ae00Return)
	}
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00If8() {
	if __ractx._ra8f53ae00Cond9() {
		__ractx._ra8f53ae00Then10()
	}
}
func (__ractx *_ra8f53ae00Ctx) execute() {
	__ractx._ra8f53ae00Step1()
	__ractx._ra8f53ae00If2()
	__ractx._ra8f53ae00If5()
	__ractx._ra8f53ae00If8()
	{
		__ractx.t5, __ractx.t6 = __ractx.v0.runSessionChat(__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v7.pending)
		panic(_ra8f53ae00Return)
	}
}

var _ra8f53ae00Return = &struct{}{}

type _ra8f53ae00Loop struct {
	id        int
	breakLoop bool
}

func _ra8f53ae00RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8f53ae00RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8f53ae00Return {
		panic(value)
	}
}
func _ra8f53ae00RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8f53ae00RecoverLoop(id, recover())
	}()
	fn()
	return
}
