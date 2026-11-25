package persona

import "fmt"

func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dThen13() {
	__ractx._ra69eb2e7dStep14()
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dIf11() {
	if __ractx._ra69eb2e7dCond12() {
		__ractx._ra69eb2e7dThen13()
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dCond16() bool {
	return __ractx.v2 > int64(len(__ractx.v5))
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dThen17() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, fmt.Errorf("%w: skill %q revision %d", ErrNotFound, __ractx.v1, __ractx.v2)
		panic(_ra69eb2e7dReturn)
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dIf15() {
	if __ractx._ra69eb2e7dCond16() {
		__ractx._ra69eb2e7dThen17()
	}
}
func (__ractx *_ra69eb2e7dCtx) execute() {
	__ractx._ra69eb2e7dIf1()
	__ractx._ra69eb2e7dIf4()
	__ractx._ra69eb2e7dStep7()
	__ractx._ra69eb2e7dIf8()
	__ractx._ra69eb2e7dIf11()
	__ractx._ra69eb2e7dIf15()
	{
		__ractx.t3, __ractx.t4 = cloneSkill(__ractx.v5[__ractx.v2-1]), nil
		panic(_ra69eb2e7dReturn)
	}
}

var _ra69eb2e7dReturn = &struct{}{}

type _ra69eb2e7dLoop struct {
	id        int
	breakLoop bool
}

func _ra69eb2e7dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra69eb2e7dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra69eb2e7dReturn {
		panic(value)
	}
}
func _ra69eb2e7dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra69eb2e7dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra69eb2e7dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra69eb2e7dLoop)
	if !_ra69eb2e7dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra69eb2e7dLoopMatches(signal _ra69eb2e7dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra69eb2e7dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra69eb2e7dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
