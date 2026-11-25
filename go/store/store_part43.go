package store

import "time"

func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep1() {
	__ractx.v2 = Summary{Session: __ractx.v0.Header.ID,
		Provider: __ractx.v0.Header.Provider, Model: __ractx.v0.Header.Model, Cwd: __ractx.v0.Header.Cwd}
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daRangeValue3() {
	__ractx.t5 = __ractx.v0.Events
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep5() {
	__ractx.v2.Last = time.UnixMilli(__ractx.v3.Time)
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daCond7() bool {
	return __ractx.v3.Role != "assistant" || len(__ractx.v3.ToolCalls) > 0
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daThen8() {
	panic(_ra43e7e2daLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daIf6() {
	if __ractx._ra43e7e2daCond7() {
		__ractx._ra43e7e2daThen8()
	}
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep9() {
	__ractx.v2.Turns++
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep10() {
	__ractx.v2.Input += __ractx.v3.Input
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep11() {
	__ractx.v2.Cached += __ractx.v3.Cached
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep12() {
	__ractx.v2.Output += __ractx.v3.Output
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep13() {
	__ractx.v2.TTFTMs += __ractx.v3.TTFTMs
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daStep14() {
	__ractx.v2.Ms += __ractx.v3.Ms
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daLoop4() {
	__ractx._ra43e7e2daStep5()
	__ractx._ra43e7e2daIf6()
	__ractx._ra43e7e2daStep9()
	__ractx._ra43e7e2daStep10()
	__ractx._ra43e7e2daStep11()
	__ractx._ra43e7e2daStep12()
	__ractx._ra43e7e2daStep13()
	__ractx._ra43e7e2daStep14()
}
func (__ractx *_ra43e7e2daCtx) _ra43e7e2daRange2() {
	__ractx._ra43e7e2daRangeValue3()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra43e7e2daRunLoop(1, func() {
			__ractx._ra43e7e2daLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra43e7e2daCtx) execute() {
	__ractx._ra43e7e2daStep1()
	__ractx._ra43e7e2daRange2()
	{
		__ractx.t1 = __ractx.v2
		panic(_ra43e7e2daReturn)
	}
}

var _ra43e7e2daReturn = &struct{}{}

type _ra43e7e2daLoop struct {
	id        int
	breakLoop bool
}

func _ra43e7e2daRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
