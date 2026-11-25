package agent

import (
	"fmt"
	"reassay/llm"
	"time"
)

func (__ractx *_ra812e9cb1Ctx) execute() {
	{
		__ractx.v7 = *new(llm.Usage)
	}
	{
		__ractx.v8 = *new(time.Duration)
	}
	__ractx._ra812e9cb1For1()
	__ractx._ra812e9cb1Step30()
	{
		__ractx.t5, __ractx.t6 = nil,
			fmt.Errorf("no finish after %d tool-call steps; stopping to avoid an infinite loop", __ractx.v3)
		panic(_ra812e9cb1Return)
	}
}

var _ra812e9cb1Return = &struct{}{}

type _ra812e9cb1Loop struct {
	id        int
	breakLoop bool
}

func _ra812e9cb1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra812e9cb1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra812e9cb1Return {
		panic(value)
	}
}
func _ra812e9cb1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra812e9cb1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra812e9cb1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra812e9cb1Loop)
	if !_ra812e9cb1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra812e9cb1LoopMatches(signal _ra812e9cb1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra812e9cb1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra812e9cb1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
