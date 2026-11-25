package bash

import (
	"context"
	osexec "os/exec"
)

func (__ractx *_ra56ce306Ctx) _ra56ce306Case12() {
	if __ractx._ra56ce306Case3() {
		__ractx._ra56ce306CaseBody4()
		return
	} else {
		__ractx._ra56ce306Case11()
	}
}
func (__ractx *_ra56ce306Ctx) _ra56ce306Switch2() {
	__ractx.t5 = __ractx.v3
	__ractx._ra56ce306Case12()
}
func (__ractx *_ra56ce306Ctx) execute() {
	__ractx._ra56ce306Step1()
	__ractx._ra56ce306Switch2()
	{
		__ractx.t1, __ractx.t2 = "", false
		panic(_ra56ce306Return)
	}
}

var _ra56ce306Return = &struct{}{}

type _ra56ce306Loop struct {
	id        int
	breakLoop bool
}

func _ra56ce306RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra56ce306RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra56ce306Return {
		panic(value)
	}
}
func _ra56ce306RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra56ce306RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra56ce306RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra56ce306Loop)
	if !_ra56ce306LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra56ce306LoopMatches(signal _ra56ce306Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra56ce306All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra56ce306Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func runObserve(ctx context.Context, dir, program string, args ...string) (string, bool) {
	cmd := osexec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(output), true
}
func observeResources(ctx context.Context, resource, dir string) (result1 resourceState) {
	__ractx := &_ra3ab42009Ctx{v0: ctx, v1: resource, v2: dir}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra3ab42009RecoverReturn(value)
	}()
	defer func() {
		_ra3ab42009RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
