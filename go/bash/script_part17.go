package bash

import "fmt"

func (__ractx *_ra19f67c28Ctx) _ra19f67c28Then19() {
	{
		__ractx.t6, __ractx.t7 = nil, fmt.Errorf("brace group needs ';' before '}'")
		panic(_ra19f67c28Return)
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28If17() {
	if __ractx._ra19f67c28Cond18() {
		__ractx._ra19f67c28Then19()
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step20() {
	__ractx.v0.index++
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step21() {
	__ractx.v10[0].Op = __ractx.v2
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step22() {
	__ractx.v10[0].enters = append(__ractx.v10[0].enters, __ractx.v9)
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step23() {
	__ractx.v12 = Atom{Line: __ractx.v0.line, Text: closerName(__ractx.v5),
		Op: OpSeq, leave: __ractx.v9, scope: __ractx.v4, state: __ractx.v0.state}
}
func (__ractx *_ra19f67c28Ctx) execute() {
	__ractx._ra19f67c28If1()
	__ractx._ra19f67c28Step4()
	__ractx._ra19f67c28Step5()
	__ractx._ra19f67c28Step6()
	__ractx._ra19f67c28Step7()
	__ractx._ra19f67c28If8()
	__ractx._ra19f67c28If11()
	__ractx._ra19f67c28If14()
	__ractx._ra19f67c28If17()
	__ractx._ra19f67c28Step20()
	__ractx._ra19f67c28Step21()
	__ractx._ra19f67c28Step22()
	__ractx._ra19f67c28Step23()
	{
		__ractx.t6, __ractx.t7 = append(__ractx.v10, __ractx.v12), nil
		panic(_ra19f67c28Return)
	}
}

var _ra19f67c28Return = &struct{}{}

type _ra19f67c28Loop struct {
	id        int
	breakLoop bool
}

func _ra19f67c28RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra19f67c28RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra19f67c28Return {
		panic(value)
	}
}
func _ra19f67c28RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra19f67c28RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra19f67c28RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra19f67c28Loop)
	if !_ra19f67c28LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra19f67c28LoopMatches(signal _ra19f67c28Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
