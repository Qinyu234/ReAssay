package bash

func parseOnePath(verb string, args []string) (result1 *step, result2 error) {
	__ractx := &_ra7af50873Ctx{v0: verb, v1: args}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra7af50873RecoverReturn(value)
	}()
	defer func() {
		_ra7af50873RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7af50873Ctx struct {
	v0     string
	v1     []string
	t2     *step
	t3     error
	v4     string
	v5     error
	v6     stepKind
	defers []func()
	t8     string
}

func (__ractx *_ra7af50873Ctx) _ra7af50873Step1() {
	__ractx.v4, __ractx.v5 = oneArg(__ractx.v1, __ractx.v0+" needs one path")
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Then4() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra7af50873Return)
	}
}
func (__ractx *_ra7af50873Ctx) _ra7af50873If2() {
	if __ractx._ra7af50873Cond3() {
		__ractx._ra7af50873Then4()
	}
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Step5() {
	__ractx.v6 = stepRm
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Case7() bool {
	return __ractx.t8 == "touch"
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Step9() {
	__ractx.v6 = stepTouch
}
func (__ractx *_ra7af50873Ctx) _ra7af50873CaseBody8() {
	__ractx._ra7af50873Step9()
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Case10() bool {
	return __ractx.t8 == "rmdir"
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Step12() {
	__ractx.v6 = stepRmdir
}
func (__ractx *_ra7af50873Ctx) _ra7af50873CaseBody11() {
	__ractx._ra7af50873Step12()
}
func (__ractx *_ra7af50873Ctx) _ra7af50873SwitchEnd13() {
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Case14() {
	if __ractx._ra7af50873Case10() {
		__ractx._ra7af50873CaseBody11()
		return
	} else {
		__ractx._ra7af50873SwitchEnd13()
	}
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Case15() {
	if __ractx._ra7af50873Case7() {
		__ractx._ra7af50873CaseBody8()
		return
	} else {
		__ractx._ra7af50873Case14()
	}
}
func (__ractx *_ra7af50873Ctx) _ra7af50873Switch6() {
	__ractx.t8 = __ractx.v0
	__ractx._ra7af50873Case15()
}
