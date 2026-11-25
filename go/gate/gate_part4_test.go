package gate

import "regexp"

func (__ractx *_ra612cee1aCtx) _ra612cee1aStep15() {
	gateFail(gateFailArgs{t: __ractx.v0, file: __ractx.v3, line: 0,
		expected: "regular file", actual: "is a directory", fix: "turn that path into a regular file"})
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aThen14() {
	__ractx._ra612cee1aStep15()
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aIf12() {
	if __ractx._ra612cee1aCond13() {
		__ractx._ra612cee1aThen14()
	}
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aLoop5() {
	__ractx._ra612cee1aStep6()
	__ractx._ra612cee1aStep7()
	__ractx._ra612cee1aIf8()
	__ractx._ra612cee1aIf12()
}
func (__ractx *_ra612cee1aCtx) _ra612cee1aRange3() {
	__ractx._ra612cee1aRangeValue4()
	for _, __ractx.v3 = range __ractx.t8 {
		if _ra612cee1aRunLoop(1, func() {
			__ractx._ra612cee1aLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra612cee1aCtx) execute() {
	__ractx._ra612cee1aStep1()
	__ractx._ra612cee1aStep2()
	__ractx._ra612cee1aRange3()
}

var _ra612cee1aReturn = &struct{}{}

type _ra612cee1aLoop struct {
	id        int
	breakLoop bool
}

func _ra612cee1aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra612cee1aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra612cee1aReturn {
		panic(value)
	}
}
func _ra612cee1aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra612cee1aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra612cee1aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra612cee1aLoop)
	if !_ra612cee1aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra612cee1aLoopMatches(signal _ra612cee1aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra612cee1aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra612cee1aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

var staleNameRE = regexp.MustCompile(`\b(?:modeld|contextd|hostd)\b`)
