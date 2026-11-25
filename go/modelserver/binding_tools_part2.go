package modelserver

import "sort"

func (__ractx *_ra728a1f95Ctx) _ra728a1f95If11() {
	if __ractx._ra728a1f95Cond12() {
		__ractx._ra728a1f95Then13()
	}
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Loop10() {
	__ractx._ra728a1f95If11()
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Range8() {
	__ractx._ra728a1f95RangeValue9()
	for _, __ractx.v7 = range __ractx.t10 {
		if _ra728a1f95RunLoop(2, func() {
			__ractx._ra728a1f95Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step16() {
	sort.Strings(__ractx.v6)
}
func (__ractx *_ra728a1f95Ctx) execute() {
	__ractx._ra728a1f95Step1()
	__ractx._ra728a1f95Range2()
	__ractx._ra728a1f95Step6()
	__ractx._ra728a1f95Step7()
	__ractx._ra728a1f95Range8()
	__ractx._ra728a1f95Step16()
	{
		__ractx.t2 = __ractx.v6
		panic(_ra728a1f95Return)
	}
}

var _ra728a1f95Return = &struct{}{}

type _ra728a1f95Loop struct {
	id        int
	breakLoop bool
}

func _ra728a1f95RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra728a1f95RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra728a1f95Return {
		panic(value)
	}
}
func _ra728a1f95RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra728a1f95RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra728a1f95RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra728a1f95Loop)
	if !_ra728a1f95LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra728a1f95LoopMatches(signal _ra728a1f95Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra728a1f95All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra728a1f95Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
