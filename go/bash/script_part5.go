package bash

func (__ractx *_ra5f7330eeCtx) _ra5f7330eeCond12() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeThen13() {
	{
		__ractx.t1, __ractx.t2 = nil, &ScriptError{Line: __ractx.v6, Reason: __ractx.v8.Error()}
		panic(_ra5f7330eeReturn)
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeIf11() {
	if __ractx._ra5f7330eeCond12() {
		__ractx._ra5f7330eeThen13()
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeCond15() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeIfInit16() {
	__ractx.v9 = rejectFD(__ractx.v7)
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeThen17() {
	{
		__ractx.t1, __ractx.t2 = nil, &ScriptError{Line: __ractx.v6, Reason: __ractx.v9.Error()}
		panic(_ra5f7330eeReturn)
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeIf14() {
	__ractx._ra5f7330eeIfInit16()
	if __ractx._ra5f7330eeCond15() {
		__ractx._ra5f7330eeThen17()
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeStep18() {
	__ractx.v10, __ractx.v8 = cutLine(__ractx.v6, __ractx.v7, __ractx.v4)
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeCond20() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeThen21() {
	{
		__ractx.t1, __ractx.t2 = nil, &ScriptError{Line: __ractx.v6, Reason: __ractx.v8.Error()}
		panic(_ra5f7330eeReturn)
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeIf19() {
	if __ractx._ra5f7330eeCond20() {
		__ractx._ra5f7330eeThen21()
	}
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeStep22() {
	__ractx.v3.Atoms = append(__ractx.v3.Atoms, __ractx.v10...)
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeLoop5() {
	__ractx._ra5f7330eeStep6()
	__ractx._ra5f7330eeIf7()
	__ractx._ra5f7330eeStep10()
	__ractx._ra5f7330eeIf11()
	__ractx._ra5f7330eeIf14()
	__ractx._ra5f7330eeStep18()
	__ractx._ra5f7330eeIf19()
	__ractx._ra5f7330eeStep22()
}
func (__ractx *_ra5f7330eeCtx) _ra5f7330eeRange3() {
	__ractx._ra5f7330eeRangeValue4()
	for _, __ractx.v5 = range __ractx.t12 {
		if _ra5f7330eeRunLoop(1, func() {
			__ractx._ra5f7330eeLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f7330eeCtx) execute() {
	__ractx._ra5f7330eeStep1()
	__ractx._ra5f7330eeStep2()
	__ractx._ra5f7330eeRange3()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra5f7330eeReturn)
	}
}

var _ra5f7330eeReturn = &struct{}{}

type _ra5f7330eeLoop struct {
	id        int
	breakLoop bool
}
