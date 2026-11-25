package main

import "reassay/store"

func (__ractx *_ra85dc77daCtx) _ra85dc77daStep19() {
	__ractx.v10.FsGroup = __ractx.v11.Group
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daRangeValue21() {
	__ractx.t18 = __ractx.v11.Atoms
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep23() {
	__ractx.v10.FsAtoms = append(__ractx.v10.FsAtoms,
		store.AtomRef{Stage: __ractx.v13.Stage, Seq: __ractx.v13.Seq, Exit: __ractx.v13.Exit, Skipped: __ractx.v13.Skipped})
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daLoop22() {
	__ractx._ra85dc77daStep23()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daRange20() {
	__ractx._ra85dc77daRangeValue21()
	for _, __ractx.v13 = range __ractx.t18 {
		if _ra85dc77daRunLoop(2, func() {
			__ractx._ra85dc77daLoop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daThen17() {
	__ractx._ra85dc77daStep18()
	__ractx._ra85dc77daStep19()
	__ractx._ra85dc77daRange20()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIf14() {
	__ractx._ra85dc77daIfInit16()
	if __ractx._ra85dc77daCond15() {
		__ractx._ra85dc77daThen17()
	}
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daRangeValue25() {
	__ractx.t19 = __ractx.v7.ToolCalls
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep27() {
	__ractx.v10.ToolCalls = append(__ractx.v10.ToolCalls,
		store.ToolCall{ID: __ractx.v14.ID, Name: __ractx.v14.Name, Arguments: __ractx.v14.Arguments})
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daLoop26() {
	__ractx._ra85dc77daStep27()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daRange24() {
	__ractx._ra85dc77daRangeValue25()
	for _, __ractx.v14 = range __ractx.t19 {
		if _ra85dc77daRunLoop(3, func() {
			__ractx._ra85dc77daLoop26()
		}) {
			return
		}
	}
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep28() {
	__ractx.v6 = append(__ractx.v6, __ractx.v10)
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daLoop4() {
	__ractx._ra85dc77daIf5()
	__ractx._ra85dc77daStep13()
	__ractx._ra85dc77daIf14()
	__ractx._ra85dc77daRange24()
	__ractx._ra85dc77daStep28()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daRange2() {
	__ractx._ra85dc77daRangeValue3()
	for _, __ractx.v7 = range __ractx.t17 {
		if _ra85dc77daRunLoop(1, func() {
			__ractx._ra85dc77daLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daCond30() bool {
	return __ractx.v15 > 0
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIfInit31() {
	__ractx.v15 = len(__ractx.v6)
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep33() {
	__ractx.v6[__ractx.v15-1].Ms = int(__ractx.v2.Milliseconds())
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep34() {
	__ractx.v6[__ractx.v15-1].TTFTMs = int(__ractx.v1.TTFT.Milliseconds())
}
