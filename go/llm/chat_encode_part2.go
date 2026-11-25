package llm

func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep14() {
	__ractx.v9.Type = "function"
	__ractx.v9.Function.Name = __ractx.v8.Name
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep15() {
	__ractx.v9.Function.Description = __ractx.v8.Description
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep16() {
	__ractx.v9.Function.Parameters = __ractx.v8.Parameters
	__ractx.v7.Tools = append(__ractx.v7.Tools, __ractx.v9)
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fLoop13() {
	{
		__ractx.v9 = *new(chatTool)
	}
	__ractx._ra7e198a3fStep14()
	__ractx._ra7e198a3fStep15()
	__ractx._ra7e198a3fStep16()
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fRange11() {
	__ractx._ra7e198a3fRangeValue12()
	for _, __ractx.v8 = range __ractx.t14 {
		if _ra7e198a3fRunLoop(2, func() {
			__ractx._ra7e198a3fLoop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fCond18() bool {
	return __ractx.v1
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep20() {
	__ractx.v7.Stream = true
	__ractx.v7.StreamOptions = &streamOptions{IncludeUsage: true}
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fThen19() {
	__ractx._ra7e198a3fStep20()
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fIf17() {
	if __ractx._ra7e198a3fCond18() {
		__ractx._ra7e198a3fThen19()
	}
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep21() {
	__ractx.v10, __ractx.v11 = marshal(__ractx.v7)
}
func (__ractx *_ra7e198a3fCtx) execute() {
	__ractx._ra7e198a3fStep1()
	__ractx._ra7e198a3fIf2()
	__ractx._ra7e198a3fRange6()
	__ractx._ra7e198a3fStep10()
	__ractx._ra7e198a3fRange11()
	__ractx._ra7e198a3fIf17()
	__ractx._ra7e198a3fStep21()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v10, "/chat/completions", __ractx.v11
		panic(_ra7e198a3fReturn)
	}
}

var _ra7e198a3fReturn = &struct{}{}

type _ra7e198a3fLoop struct {
	id        int
	breakLoop bool
}

func _ra7e198a3fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7e198a3fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7e198a3fReturn {
		panic(value)
	}
}
func _ra7e198a3fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7e198a3fRecoverLoop(id, recover())
	}()
	fn()
	return
}
