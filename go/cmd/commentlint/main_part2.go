package main

import "fmt"

func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86If15() {
	if __ractx._ra8c03fa86Cond16() {
		__ractx._ra8c03fa86Then17()
	}
}
func (__ractx *_ra8c03fa86Ctx) _ra8c03fa86Step19() {
	fmt.Println("comment check passed")
}
func (__ractx *_ra8c03fa86Ctx) execute() {
	__ractx._ra8c03fa86Step1()
	__ractx._ra8c03fa86If2()
	__ractx._ra8c03fa86Step6()
	__ractx._ra8c03fa86If7()
	__ractx._ra8c03fa86Range11()
	__ractx._ra8c03fa86If15()
	__ractx._ra8c03fa86Step19()
}

var _ra8c03fa86Return = &struct{}{}

type _ra8c03fa86Loop struct {
	id        int
	breakLoop bool
}

func _ra8c03fa86RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8c03fa86RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8c03fa86Return {
		panic(value)
	}
}
func _ra8c03fa86RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8c03fa86RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8c03fa86RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8c03fa86Loop)
	if !_ra8c03fa86LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8c03fa86LoopMatches(signal _ra8c03fa86Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8c03fa86All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8c03fa86Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
