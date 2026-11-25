package main

import (
	"fmt"
	"os"
)

func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then30() {
	__ractx._ra5711ae89Step31()
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If28() {
	if __ractx._ra5711ae89Cond29() {
		__ractx._ra5711ae89Then30()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Step32() {
	fmt.Fprintf(os.Stderr,
		"— %s [%s] | input %d uncached + %d cached | output %d | TTFT"+" %s | total %s | %.0f tok/s\n",
		__ractx.v4.Model, __ractx.v0.ID(), __ractx.v4.Usage.Input,
		__ractx.v4.Usage.CacheRead, __ractx.v4.Usage.Output,
		ms(__ractx.v4.TTFT), ms(__ractx.v7), tokPerSec(__ractx.v4.Usage.Output, __ractx.v7))
}
func (__ractx *_ra5711ae89Ctx) execute() {
	__ractx._ra5711ae89Step1()
	__ractx._ra5711ae89If2()
	__ractx._ra5711ae89If6()
	__ractx._ra5711ae89If17()
	__ractx._ra5711ae89If20()
	__ractx._ra5711ae89If24()
	__ractx._ra5711ae89If28()
	__ractx._ra5711ae89Step32()
	{
		__ractx.t10 = nil
		panic(_ra5711ae89Return)
	}
}

var _ra5711ae89Return = &struct{}{}

type _ra5711ae89Loop struct {
	id        int
	breakLoop bool
}

func _ra5711ae89RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5711ae89RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5711ae89Return {
		panic(value)
	}
}
func _ra5711ae89RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5711ae89RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5711ae89RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5711ae89Loop)
	if !_ra5711ae89LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5711ae89LoopMatches(signal _ra5711ae89Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5711ae89All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5711ae89Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
