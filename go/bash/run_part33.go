package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_ra5309f706Ctx) execute() {
	__ractx._ra5309f706Step1()
	__ractx._ra5309f706If2()
	__ractx._ra5309f706Step5()
	__ractx._ra5309f706If6()
	__ractx._ra5309f706Step9()
	__ractx._ra5309f706Step10()
	{
		__ractx.v11 = *new([]string)
	}
	__ractx._ra5309f706Step11()
	__ractx._ra5309f706For12()
	__ractx._ra5309f706If29()
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = strings.Join(__ractx.v11, "\n")+"\n", nil, nil
		panic(_ra5309f706Return)
	}
}

var _ra5309f706Return = &struct{}{}

type _ra5309f706Loop struct {
	id        int
	breakLoop bool
}

func _ra5309f706RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5309f706RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5309f706Return {
		panic(value)
	}
}
func _ra5309f706RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5309f706RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5309f706RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5309f706Loop)
	if !_ra5309f706LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5309f706LoopMatches(signal _ra5309f706Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5309f706All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5309f706Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func pipeStep(w *world.World, s *step, cwd string, mount Mount) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_ra1c2661d6Ctx{v0: w, v1: s, v2: cwd, v3: mount}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		result3 = __ractx.t6
		_ra1c2661d6RecoverReturn(value)
	}()
	defer func() {
		_ra1c2661d6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
