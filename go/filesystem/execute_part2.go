package filesystem

import (
	"strings"
	"time"
)

func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step16() {
	__ractx.v9 = __ractx.v17.cwd
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step17() {
	__ractx.v10.WriteString(__ractx.v17.text)
	applyAtomResult(&__ractx.v8, &__ractx.v15, &__ractx.v16, __ractx.v17)
	__ractx.v11 = __ractx.v17.err == nil && __ractx.v17.exit == 0
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Loop5() {
	__ractx._ra31ae3622If6()
	__ractx._ra31ae3622Step10()
	__ractx._ra31ae3622If11()
	__ractx._ra31ae3622Step15()
	__ractx._ra31ae3622Step16()
	__ractx._ra31ae3622Step17()
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Range3() {
	__ractx._ra31ae3622RangeValue4()
	for __ractx.v12, __ractx.v13 = range __ractx.t19 {
		if _ra31ae3622RunLoop(1, func() {
			__ractx._ra31ae3622Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step18() {
	__ractx.v8.Output = __ractx.v10.String()
	__ractx.v8.Cwd = __ractx.v9
	__ractx.v8.Wall = time.Since(__ractx.v6)
}
func (__ractx *_ra31ae3622Ctx) execute() {
	__ractx._ra31ae3622Step1()
	{
		__ractx.v10 = *new(strings.Builder)
	}
	__ractx._ra31ae3622Step2()
	__ractx._ra31ae3622Range3()
	__ractx._ra31ae3622Step18()
	{
		__ractx.t7 = __ractx.v8
		panic(_ra31ae3622Return)
	}
}

var _ra31ae3622Return = &struct{}{}

type _ra31ae3622Loop struct {
	id        int
	breakLoop bool
}

func _ra31ae3622RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra31ae3622RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra31ae3622Return {
		panic(value)
	}
}
func _ra31ae3622RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra31ae3622RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra31ae3622RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra31ae3622Loop)
	if !_ra31ae3622LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra31ae3622LoopMatches(signal _ra31ae3622Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra31ae3622All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
