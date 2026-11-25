package filesystem

import (
	"fmt"
	"strings"
)

func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step20() {
	__ractx.v8.WriteString(__ractx.v11)
	__ractx.v9++
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Loop15() {
	__ractx._ra26c74bb6Step16()
	__ractx._ra26c74bb6If17()
	__ractx._ra26c74bb6Step20()
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Post21() {
	__ractx.v10++
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6For12() {
	__ractx._ra26c74bb6Init13()
	for __ractx._ra26c74bb6Cond14() {
		if _ra26c74bb6RunLoop(1, func() {
			__ractx._ra26c74bb6Loop15()
		}) {
			return
		}
		__ractx._ra26c74bb6Post21()
	}
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Cond23() bool {
	return __ractx.v6+__ractx.v9 < len(__ractx.v5)
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step25() {
	fmt.Fprintf(&__ractx.v8, "… (%d lines total; from line %d only %d lines shown)\n",
		len(__ractx.v5), __ractx.v1, __ractx.v9)
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Then24() {
	__ractx._ra26c74bb6Step25()
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6If22() {
	if __ractx._ra26c74bb6Cond23() {
		__ractx._ra26c74bb6Then24()
	}
}
func (__ractx *_ra26c74bb6Ctx) execute() {
	__ractx._ra26c74bb6Step1()
	__ractx._ra26c74bb6If2()
	__ractx._ra26c74bb6Step6()
	__ractx._ra26c74bb6If7()
	{
		__ractx.v8 = *new(strings.Builder)
	}
	__ractx._ra26c74bb6Step11()
	__ractx._ra26c74bb6For12()
	__ractx._ra26c74bb6If22()
	{
		__ractx.t3, __ractx.t4 = __ractx.v8.String(), __ractx.v9
		panic(_ra26c74bb6Return)
	}
}

var _ra26c74bb6Return = &struct{}{}

type _ra26c74bb6Loop struct {
	id        int
	breakLoop bool
}

func _ra26c74bb6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra26c74bb6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra26c74bb6Return {
		panic(value)
	}
}
func _ra26c74bb6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra26c74bb6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra26c74bb6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra26c74bb6Loop)
	if !_ra26c74bb6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra26c74bb6LoopMatches(signal _ra26c74bb6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
