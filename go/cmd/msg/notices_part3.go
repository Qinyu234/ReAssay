package main

import "reassay/bash"

func (__ractx *_ra1118c806Ctx) _ra1118c806Cond15() bool {
	return __ractx.v0.Truncated
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Step17() {
	__ractx.v2 += " · output truncated, full text " + __ractx.v0.FullPath
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Then16() {
	__ractx._ra1118c806Step17()
}
func (__ractx *_ra1118c806Ctx) _ra1118c806If14() {
	if __ractx._ra1118c806Cond15() {
		__ractx._ra1118c806Then16()
	}
}
func (__ractx *_ra1118c806Ctx) execute() {
	__ractx._ra1118c806Step1()
	__ractx._ra1118c806If2()
	__ractx._ra1118c806If6()
	__ractx._ra1118c806If10()
	__ractx._ra1118c806If14()
	{
		__ractx.t1 = __ractx.v2
		panic(_ra1118c806Return)
	}
}

var _ra1118c806Return = &struct{}{}

type _ra1118c806Loop struct {
	id        int
	breakLoop bool
}

func _ra1118c806RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1118c806RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1118c806Return {
		panic(value)
	}
}
func _ra1118c806RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1118c806RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1118c806RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1118c806Loop)
	if !_ra1118c806LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1118c806LoopMatches(signal _ra1118c806Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1118c806All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1118c806Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func resolveMount(owner, project, workspace string) (result1 bash.Mount, result2 error) {
	__ractx := &_ra72899cf3Ctx{v0: owner, v1: project, v2: workspace}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra72899cf3RecoverReturn(value)
	}()
	defer func() {
		_ra72899cf3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
