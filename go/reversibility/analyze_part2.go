package reversibility

import "strings"

func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCase19() {
	if __ractx._ra4b6aa3ffCase11() {
		__ractx._ra4b6aa3ffCaseBody12()
		return
	} else {
		__ractx._ra4b6aa3ffCase18()
	}
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffSwitch10() {
	__ractx.t9 = __ractx.v5
	__ractx._ra4b6aa3ffCase19()
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffCond21() bool {
	return __ractx.v6 != "" && !containsString(__ractx.v3, __ractx.v6)
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep23() {
	__ractx.v3 = append(__ractx.v3, __ractx.v6)
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffThen22() {
	__ractx._ra4b6aa3ffStep23()
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffIf20() {
	if __ractx._ra4b6aa3ffCond21() {
		__ractx._ra4b6aa3ffThen22()
	}
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffLoop4() {
	__ractx._ra4b6aa3ffStep5()
	__ractx._ra4b6aa3ffIf6()
	__ractx._ra4b6aa3ffSwitch10()
	__ractx._ra4b6aa3ffIf20()
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffRange2() {
	__ractx._ra4b6aa3ffRangeValue3()
	for _, __ractx.v4 = range __ractx.t8 {
		if _ra4b6aa3ffRunLoop(1, func() {
			__ractx._ra4b6aa3ffLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra4b6aa3ffCtx) _ra4b6aa3ffStep24() {
	__ractx.v2.Reason = strings.Join(__ractx.v3, "; ")
}
func (__ractx *_ra4b6aa3ffCtx) execute() {
	__ractx._ra4b6aa3ffStep1()
	{
		__ractx.v3 = *new([]string)
	}
	__ractx._ra4b6aa3ffRange2()
	__ractx._ra4b6aa3ffStep24()
	{
		__ractx.t1 = __ractx.v2
		panic(_ra4b6aa3ffReturn)
	}
}

var _ra4b6aa3ffReturn = &struct{}{}

type _ra4b6aa3ffLoop struct {
	id        int
	breakLoop bool
}

func _ra4b6aa3ffRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4b6aa3ffRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4b6aa3ffReturn {
		panic(value)
	}
}
func _ra4b6aa3ffRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4b6aa3ffRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4b6aa3ffRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4b6aa3ffLoop)
	if !_ra4b6aa3ffLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
