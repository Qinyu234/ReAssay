package llm

import "strings"

func (__ractx *_ra88efbd90Ctx) _ra88efbd90If29() {
	if __ractx._ra88efbd90Cond30() {
		__ractx._ra88efbd90Then31()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond34() bool {
	return __ractx.v8 != "text/event-stream"
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90IfInit35() {
	__ractx.v8 = __ractx.v2.header.Get("Accept")
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step37() {
	__ractx.v0.Fatalf("Accept = %q", __ractx.v8)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then36() {
	__ractx._ra88efbd90Step37()
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90If33() {
	__ractx._ra88efbd90IfInit35()
	if __ractx._ra88efbd90Cond34() {
		__ractx._ra88efbd90Then36()
	}
}
func (__ractx *_ra88efbd90Ctx) execute() {
	__ractx._ra88efbd90Step1()
	{
		__ractx.v3 = *new(strings.Builder)
	}
	__ractx._ra88efbd90Step2()
	__ractx._ra88efbd90If3()
	__ractx._ra88efbd90If7()
	__ractx._ra88efbd90If11()
	__ractx._ra88efbd90If15()
	__ractx._ra88efbd90If19()
	__ractx._ra88efbd90Step23()
	__ractx._ra88efbd90If24()
	__ractx._ra88efbd90Step28()
	__ractx._ra88efbd90If29()
	__ractx._ra88efbd90If33()
}

var _ra88efbd90Return = &struct{}{}

type _ra88efbd90Loop struct {
	id        int
	breakLoop bool
}

func _ra88efbd90RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra88efbd90RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra88efbd90Return {
		panic(value)
	}
}
func _ra88efbd90RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra88efbd90RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra88efbd90RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra88efbd90Loop)
	if !_ra88efbd90LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra88efbd90LoopMatches(signal _ra88efbd90Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra88efbd90All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
