package main

import (
	"fmt"
	"reassay/cases"
)

func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Cond15() bool {
	return !__ractx.v2
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Step17() {
	fmt.Fprintf(__ractx.v3, "Set %s=1 to run toolchain integration tests.\n", cases.RunEnv)
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Then16() {
	__ractx._ra5f47ca34Step17()
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34If14() {
	if __ractx._ra5f47ca34Cond15() {
		__ractx._ra5f47ca34Then16()
	}
}
func (__ractx *_ra5f47ca34Ctx) execute() {
	__ractx._ra5f47ca34Step1()
	__ractx._ra5f47ca34Range2()
	__ractx._ra5f47ca34If6()
	__ractx._ra5f47ca34Range9()
	__ractx._ra5f47ca34Step13()
	__ractx._ra5f47ca34If14()
	{
		__ractx.t4 = 0
		panic(_ra5f47ca34Return)
	}
}

var _ra5f47ca34Return = &struct{}{}

type _ra5f47ca34Loop struct {
	id        int
	breakLoop bool
}

func _ra5f47ca34RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5f47ca34RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5f47ca34Return {
		panic(value)
	}
}
func _ra5f47ca34RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5f47ca34RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5f47ca34RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5f47ca34Loop)
	if !_ra5f47ca34LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5f47ca34LoopMatches(signal _ra5f47ca34Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5f47ca34All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5f47ca34Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
