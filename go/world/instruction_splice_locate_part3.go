package world

import "fmt"

func (__ractx *_rad4de0eafCtx) _rad4de0eafSwitchDefault21() {
	__ractx._rad4de0eafRange22()
	__ractx._rad4de0eafRange28()
	{
		__ractx.t4, __ractx.t5 = 0,
			fmt.Errorf("these bytes occur %d times in the file and hint=%d does not "+"match; refusing to guess",
				len(__ractx.v6), __ractx.v3)
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCase34() {
	if __ractx._rad4de0eafCase19() {
		__ractx._rad4de0eafCaseBody20()
		return
	} else {
		__ractx._rad4de0eafSwitchDefault21()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCase35() {
	if __ractx._rad4de0eafCase17() {
		__ractx._rad4de0eafCaseBody18()
		return
	} else {
		__ractx._rad4de0eafCase34()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafSwitch16() {
	__ractx.t11 = len(__ractx.v6)
	__ractx._rad4de0eafCase35()
}
func (__ractx *_rad4de0eafCtx) execute() {
	__ractx._rad4de0eafIf1()
	__ractx._rad4de0eafIf4()
	{
		__ractx.v6 = *new([]int)
	}
	__ractx._rad4de0eafFor7()
	__ractx._rad4de0eafSwitch16()
}

var _rad4de0eafReturn = &struct{}{}

type _rad4de0eafLoop struct {
	id        int
	breakLoop bool
}

func _rad4de0eafRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad4de0eafRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad4de0eafReturn {
		panic(value)
	}
}
func _rad4de0eafRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad4de0eafRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad4de0eafRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad4de0eafLoop)
	if !_rad4de0eafLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad4de0eafLoopMatches(signal _rad4de0eafLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad4de0eafAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad4de0eafAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
