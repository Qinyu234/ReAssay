package auth

import "fmt"

func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Range9() {
	__ractx._ra6ea9ed98RangeValue10()
	for _, __ractx.v8 = range __ractx.t13 {
		if _ra6ea9ed98RunLoop(2, func() {
			__ractx._ra6ea9ed98Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Cond21() bool {
	return !__ractx.v7
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Then22() {
	{
		__ractx.t3 = fmt.Errorf("permission escalation: %s path pattern %q is not covered by parent rights %s",
			__ractx.v2, __ractx.v4, formatList(__ractx.v1))
		panic(_ra6ea9ed98Return)
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98If20() {
	if __ractx._ra6ea9ed98Cond21() {
		__ractx._ra6ea9ed98Then22()
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Loop3() {
	__ractx._ra6ea9ed98Step4()
	__ractx._ra6ea9ed98If5()
	__ractx._ra6ea9ed98Step8()
	__ractx._ra6ea9ed98Range9()
	__ractx._ra6ea9ed98If20()
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Range1() {
	__ractx._ra6ea9ed98RangeValue2()
	for _, __ractx.v4 = range __ractx.t12 {
		if _ra6ea9ed98RunLoop(1, func() {
			__ractx._ra6ea9ed98Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra6ea9ed98Ctx) execute() {
	__ractx._ra6ea9ed98Range1()
	{
		__ractx.t3 = nil
		panic(_ra6ea9ed98Return)
	}
}

var _ra6ea9ed98Return = &struct{}{}

type _ra6ea9ed98Loop struct {
	id        int
	breakLoop bool
}

func _ra6ea9ed98RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6ea9ed98RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6ea9ed98Return {
		panic(value)
	}
}
func _ra6ea9ed98RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6ea9ed98RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6ea9ed98RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6ea9ed98Loop)
	if !_ra6ea9ed98LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6ea9ed98LoopMatches(signal _ra6ea9ed98Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6ea9ed98All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
