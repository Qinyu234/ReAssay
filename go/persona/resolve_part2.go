package persona

func (__ractx *_ra8e45952bCtx) _ra8e45952bThen17() {
	{
		__ractx.t4, __ractx.t5 = Resolved{}, __ractx.v14
		panic(_ra8e45952bReturn)
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bIf15() {
	if __ractx._ra8e45952bCond16() {
		__ractx._ra8e45952bThen17()
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep18() {
	__ractx.v9.Skills = append(__ractx.v9.Skills,
		ResolvedSkill{ID: __ractx.v13.ID, Revision: __ractx.v13.Revision,
			Instructions: __ractx.v13.Instructions, Tools: append([]string(nil), __ractx.v13.Tools...)})
	__ractx.v9.Instructions = append(__ractx.v9.Instructions, __ractx.v13.Instructions)
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bRangeValue20() {
	__ractx.t18 = __ractx.v13.Tools
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bCond23() bool {
	return __ractx.v11[__ractx.v15]
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bThen24() {
	panic(_ra8e45952bLoop{id: 2, breakLoop: false})
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bIf22() {
	if __ractx._ra8e45952bCond23() {
		__ractx._ra8e45952bThen24()
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep25() {
	__ractx.v11[__ractx.v15] = true
	__ractx.v9.Tools = append(__ractx.v9.Tools, __ractx.v15)
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bLoop21() {
	__ractx._ra8e45952bIf22()
	__ractx._ra8e45952bStep25()
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bRange19() {
	__ractx._ra8e45952bRangeValue20()
	for _, __ractx.v15 = range __ractx.t18 {
		if _ra8e45952bRunLoop(2, func() {
			__ractx._ra8e45952bLoop21()
		}) {
			return
		}
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bLoop10() {
	__ractx._ra8e45952bIf11()
	__ractx._ra8e45952bStep14()
	__ractx._ra8e45952bIf15()
	__ractx._ra8e45952bStep18()
	__ractx._ra8e45952bRange19()
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bRange8() {
	__ractx._ra8e45952bRangeValue9()
	for _, __ractx.v12 = range __ractx.t17 {
		if _ra8e45952bRunLoop(1, func() {
			__ractx._ra8e45952bLoop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep26() {
	__ractx.v9.Digest = digestResolved(__ractx.v9)
}
func (__ractx *_ra8e45952bCtx) execute() {
	__ractx._ra8e45952bStep1()
	{
		deferFn := __ractx.v0.mu.RUnlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra8e45952bStep2()
	__ractx._ra8e45952bIf3()
	__ractx._ra8e45952bStep6()
	__ractx._ra8e45952bStep7()
	__ractx._ra8e45952bRange8()
	__ractx._ra8e45952bStep26()
	{
		__ractx.t4, __ractx.t5 = __ractx.v9, nil
		panic(_ra8e45952bReturn)
	}
}

var _ra8e45952bReturn = &struct{}{}
