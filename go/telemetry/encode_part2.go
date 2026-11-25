package telemetry

import (
	"fmt"
	"strings"
)

func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76CaseBody11() {
	{
		__ractx.t1 = strings.Join(__ractx.v0.AsStringSlice(), ",")
		panic(_ra8ca89f76Return)
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76SwitchDefault12() {
	{
		__ractx.t1 = fmt.Sprint(__ractx.v0.AsInterface())
		panic(_ra8ca89f76Return)
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case13() {
	if __ractx._ra8ca89f76Case10() {
		__ractx._ra8ca89f76CaseBody11()
		return
	} else {
		__ractx._ra8ca89f76SwitchDefault12()
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case14() {
	if __ractx._ra8ca89f76Case8() {
		__ractx._ra8ca89f76CaseBody9()
		return
	} else {
		__ractx._ra8ca89f76Case13()
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case15() {
	if __ractx._ra8ca89f76Case6() {
		__ractx._ra8ca89f76CaseBody7()
		return
	} else {
		__ractx._ra8ca89f76Case14()
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case16() {
	if __ractx._ra8ca89f76Case4() {
		__ractx._ra8ca89f76CaseBody5()
		return
	} else {
		__ractx._ra8ca89f76Case15()
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case17() {
	if __ractx._ra8ca89f76Case2() {
		__ractx._ra8ca89f76CaseBody3()
		return
	} else {
		__ractx._ra8ca89f76Case16()
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Switch1() {
	__ractx.t3 = __ractx.v0.Type()
	__ractx._ra8ca89f76Case17()
}
func (__ractx *_ra8ca89f76Ctx) execute() {
	__ractx._ra8ca89f76Switch1()
}

var _ra8ca89f76Return = &struct{}{}

type _ra8ca89f76Loop struct {
	id        int
	breakLoop bool
}

func _ra8ca89f76RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8ca89f76RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8ca89f76Return {
		panic(value)
	}
}
func _ra8ca89f76RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8ca89f76RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8ca89f76RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8ca89f76Loop)
	if !_ra8ca89f76LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
