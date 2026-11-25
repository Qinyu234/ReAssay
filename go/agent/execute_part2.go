package agent

import "time"

func (__ractx *_ra5765f026Ctx) _ra5765f026Case19() {
	if __ractx._ra5765f026Case3() {
		__ractx._ra5765f026CaseBody4()
		return
	} else {
		__ractx._ra5765f026SwitchDefault17()
	}
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Switch2() {
	__ractx.t10 = __ractx.v3.Name
	__ractx._ra5765f026Case19()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Cond21() bool {
	return __ractx.v6.Wall == 0
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Step23() {
	__ractx.v6.Wall = time.Since(__ractx.v5)
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Then22() {
	__ractx._ra5765f026Step23()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026If20() {
	if __ractx._ra5765f026Cond21() {
		__ractx._ra5765f026Then22()
	}
}
func (__ractx *_ra5765f026Ctx) execute() {
	__ractx._ra5765f026Step1()
	{
		__ractx.v6 = *new(Result)
	}
	__ractx._ra5765f026Switch2()
	__ractx._ra5765f026If20()
	{
		__ractx.t4 = __ractx.v6
		panic(_ra5765f026Return)
	}
}

var _ra5765f026Return = &struct{}{}

type _ra5765f026Loop struct {
	id        int
	breakLoop bool
}

func _ra5765f026RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5765f026RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5765f026Return {
		panic(value)
	}
}
func _ra5765f026RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5765f026RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5765f026RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5765f026Loop)
	if !_ra5765f026LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5765f026LoopMatches(signal _ra5765f026Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5765f026All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5765f026Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
