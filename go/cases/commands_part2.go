package cases

import "strings"

func (__ractx *_ra8487db7aCtx) _ra8487db7aLoop13() {
	__ractx._ra8487db7aIf14()
}
func (__ractx *_ra8487db7aCtx) _ra8487db7aRange11() {
	__ractx._ra8487db7aRangeValue12()
	for _, __ractx.v5 = range __ractx.t7 {
		if _ra8487db7aRunLoop(1, func() {
			__ractx._ra8487db7aLoop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra8487db7aCtx) execute() {
	__ractx._ra8487db7aIf1()
	__ractx._ra8487db7aStep4()
	__ractx._ra8487db7aIf5()
	__ractx._ra8487db7aIf8()
	__ractx._ra8487db7aRange11()
	{
		__ractx.t3 = nil
		panic(_ra8487db7aReturn)
	}
}

var _ra8487db7aReturn = &struct{}{}

type _ra8487db7aLoop struct {
	id        int
	breakLoop bool
}

func _ra8487db7aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8487db7aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8487db7aReturn {
		panic(value)
	}
}
func _ra8487db7aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8487db7aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8487db7aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8487db7aLoop)
	if !_ra8487db7aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8487db7aLoopMatches(signal _ra8487db7aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8487db7aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8487db7aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func idProgramLanguage(id string) string {
	prefix, _, _ := strings.Cut(id, "-")
	return prefix
}
func validateLanguageCommands(plan Plan, variant Variant) (result1 error) {
	__ractx := &_raf9c58fdbCtx{v0: plan, v1: variant}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raf9c58fdbRecoverReturn(value)
	}()
	defer func() {
		_raf9c58fdbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
