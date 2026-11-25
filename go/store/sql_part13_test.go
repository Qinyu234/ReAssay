package store

func (__ractx *_ra4d3697fCtx) _ra4d3697fIf25() {
	if __ractx._ra4d3697fCond26() {
		__ractx._ra4d3697fThen27()
	}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep29() {
	__ractx.v11 = __ractx.v7.Messages()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fRangeValue31() {
	__ractx.t14 = __ractx.v11
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond34() bool {
	return __ractx.v12.Type == "todo" || __ractx.v12.Type == "notice"
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep36() {
	__ractx.v0.Fatalf("asides leaked into Messages: %+v", __ractx.v12)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen35() {
	__ractx._ra4d3697fStep36()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIf33() {
	if __ractx._ra4d3697fCond34() {
		__ractx._ra4d3697fThen35()
	}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fLoop32() {
	__ractx._ra4d3697fIf33()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fRange30() {
	__ractx._ra4d3697fRangeValue31()
	for _, __ractx.v12 = range __ractx.t14 {
		if _ra4d3697fRunLoop(1, func() {
			__ractx._ra4d3697fLoop32()
		}) {
			return
		}
	}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond38() bool {
	return len(__ractx.v11) != 4
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep40() {
	__ractx.v0.Fatalf("Messages should have 4 messages, got %d", len(__ractx.v11))
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen39() {
	__ractx._ra4d3697fStep40()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIf37() {
	if __ractx._ra4d3697fCond38() {
		__ractx._ra4d3697fThen39()
	}
}
func (__ractx *_ra4d3697fCtx) execute() {
	__ractx._ra4d3697fStep1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra4d3697fStep2()
	__ractx._ra4d3697fIf3()
	__ractx._ra4d3697fStep7()
	__ractx._ra4d3697fStep8()
	__ractx._ra4d3697fIf9()
	__ractx._ra4d3697fStep14()
	__ractx._ra4d3697fIf15()
	__ractx._ra4d3697fIf19()
	__ractx._ra4d3697fStep24()
	__ractx._ra4d3697fIf25()
	__ractx._ra4d3697fStep29()
	__ractx._ra4d3697fRange30()
	__ractx._ra4d3697fIf37()
}

var _ra4d3697fReturn = &struct{}{}

type _ra4d3697fLoop struct {
	id        int
	breakLoop bool
}

func _ra4d3697fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
