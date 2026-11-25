package store

import (
	"fmt"
	"strings"
)

func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step21() {
	__ractx.v2.WriteRune(__ractx.v4)
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Then20() {
	__ractx._ra89fc7105Step21()
	panic(_ra89fc7105Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105If18() {
	if __ractx._ra89fc7105Cond19() {
		__ractx._ra89fc7105Then20()
	}
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step22() {
	fmt.Fprintf(&__ractx.v2, "~%04X", __ractx.v4)
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Loop6() {
	__ractx._ra89fc7105Switch7()
	__ractx._ra89fc7105Step17()
	__ractx._ra89fc7105If18()
	__ractx._ra89fc7105Step22()
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Range4() {
	__ractx._ra89fc7105RangeValue5()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra89fc7105RunLoop(1, func() {
			__ractx._ra89fc7105Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra89fc7105Ctx) _ra89fc7105Step23() {
	__ractx.v2.WriteString("--")
}
func (__ractx *_ra89fc7105Ctx) execute() {
	__ractx._ra89fc7105Step1()
	{
		__ractx.v2 = *new(strings.Builder)
	}
	__ractx._ra89fc7105Step2()
	__ractx._ra89fc7105Step3()
	__ractx._ra89fc7105Range4()
	__ractx._ra89fc7105Step23()
	{
		__ractx.t1 = __ractx.v2.String()
		panic(_ra89fc7105Return)
	}
}

var _ra89fc7105Return = &struct{}{}

type _ra89fc7105Loop struct {
	id        int
	breakLoop bool
}

func _ra89fc7105RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra89fc7105RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra89fc7105Return {
		panic(value)
	}
}
func _ra89fc7105RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra89fc7105RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra89fc7105RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra89fc7105Loop)
	if !_ra89fc7105LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra89fc7105LoopMatches(signal _ra89fc7105Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
