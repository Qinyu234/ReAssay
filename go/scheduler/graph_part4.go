package scheduler

import (
	"fmt"
	"unicode/utf8"
)

func _ra555f4affAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra555f4affAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func CapOutput(s string, max int) (result1 string) {
	__ractx := &_ra158bab61Ctx{v0: s, v1: max}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra158bab61RecoverReturn(value)
	}()
	defer func() {
		_ra158bab61RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra158bab61Ctx struct {
	v0     string
	v1     int
	t2     string
	v3     int
	defers []func()
}

func (__ractx *_ra158bab61Ctx) _ra158bab61Cond2() bool {
	return __ractx.v1 <= 0 || len(__ractx.v0) <= __ractx.v1
}
func (__ractx *_ra158bab61Ctx) _ra158bab61Then3() {
	{
		__ractx.t2 = __ractx.v0
		panic(_ra158bab61Return)
	}
}
func (__ractx *_ra158bab61Ctx) _ra158bab61If1() {
	if __ractx._ra158bab61Cond2() {
		__ractx._ra158bab61Then3()
	}
}
func (__ractx *_ra158bab61Ctx) _ra158bab61Step4() {
	__ractx.v3 = __ractx.v1
}
func (__ractx *_ra158bab61Ctx) _ra158bab61Cond6() bool {
	return __ractx.v3 > 0 && !utf8.RuneStart(__ractx.v0[__ractx.v3])
}
func (__ractx *_ra158bab61Ctx) _ra158bab61Step8() {
	__ractx.v3--
}
func (__ractx *_ra158bab61Ctx) _ra158bab61Loop7() {
	__ractx._ra158bab61Step8()
}
func (__ractx *_ra158bab61Ctx) _ra158bab61For5() {
	for __ractx._ra158bab61Cond6() {
		if _ra158bab61RunLoop(1, func() {
			__ractx._ra158bab61Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra158bab61Ctx) execute() {
	__ractx._ra158bab61If1()
	__ractx._ra158bab61Step4()
	__ractx._ra158bab61For5()
	{
		__ractx.t2 = __ractx.v0[:__ractx.v3] + fmt.Sprintf("\n[output truncated: %d of %d bytes]",
			__ractx.v3, len(__ractx.v0))
		panic(_ra158bab61Return)
	}
}

var _ra158bab61Return = &struct{}{}

type _ra158bab61Loop struct {
	id        int
	breakLoop bool
}

func _ra158bab61RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
