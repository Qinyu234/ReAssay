package modelserver

import "strings"

func (__ractx *_ra9dfb04cCtx) _ra9dfb04cCond2() bool {
	return isLoopbackURL(__ractx.v1)
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cThen3() {
	{
		__ractx.t2 = true
		panic(_ra9dfb04cReturn)
	}
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cIf1() {
	if __ractx._ra9dfb04cCond2() {
		__ractx._ra9dfb04cThen3()
	}
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cStep4() {
	__ractx.v3 = strings.TrimRight(__ractx.v1.String(), "/") + "/"
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cRangeValue6() {
	__ractx.t6 = __ractx.v0.rules
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cCond9() bool {
	return strings.HasPrefix(__ractx.v3, __ractx.v4.raw)
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cThen10() {
	{
		__ractx.t2 = true
		panic(_ra9dfb04cReturn)
	}
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cIf8() {
	if __ractx._ra9dfb04cCond9() {
		__ractx._ra9dfb04cThen10()
	}
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cLoop7() {
	__ractx._ra9dfb04cIf8()
}
func (__ractx *_ra9dfb04cCtx) _ra9dfb04cRange5() {
	__ractx._ra9dfb04cRangeValue6()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra9dfb04cRunLoop(1, func() {
			__ractx._ra9dfb04cLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra9dfb04cCtx) execute() {
	__ractx._ra9dfb04cIf1()
	__ractx._ra9dfb04cStep4()
	__ractx._ra9dfb04cRange5()
	{
		__ractx.t2 = false
		panic(_ra9dfb04cReturn)
	}
}

var _ra9dfb04cReturn = &struct{}{}

type _ra9dfb04cLoop struct {
	id        int
	breakLoop bool
}

func _ra9dfb04cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9dfb04cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9dfb04cReturn {
		panic(value)
	}
}
func _ra9dfb04cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9dfb04cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9dfb04cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9dfb04cLoop)
	if !_ra9dfb04cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
