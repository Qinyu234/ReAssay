package codemode

import (
	"errors"
	"reassay/bash"
)

func verifyStages(stages []Stage, script *bash.Script) (result1 error) {
	__ractx := &_rae67c4f09Ctx{v0: stages, v1: script}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rae67c4f09RecoverReturn(value)
	}()
	defer func() {
		_rae67c4f09RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae67c4f09Ctx struct {
	v0     []Stage
	v1     *bash.Script
	t2     error
	v3     int
	v4     bash.Atom
	v5     error
	defers []func()
	t7     []bash.Atom
}

func (__ractx *_rae67c4f09Ctx) _rae67c4f09Cond2() bool {
	return len(__ractx.v1.Atoms) != len(__ractx.v0)
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09Then3() {
	{
		__ractx.t2 = errors.New("codemode: compiled stages are inconsistent")
		panic(_rae67c4f09Return)
	}
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09If1() {
	if __ractx._rae67c4f09Cond2() {
		__ractx._rae67c4f09Then3()
	}
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09RangeValue5() {
	__ractx.t7 = __ractx.v1.Atoms
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09Cond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09IfInit9() {
	__ractx.v5 = verifyStage(__ractx.v0[__ractx.v3], __ractx.v4)
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09Then10() {
	{
		__ractx.t2 = __ractx.v5
		panic(_rae67c4f09Return)
	}
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09If7() {
	__ractx._rae67c4f09IfInit9()
	if __ractx._rae67c4f09Cond8() {
		__ractx._rae67c4f09Then10()
	}
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09Loop6() {
	__ractx._rae67c4f09If7()
}
func (__ractx *_rae67c4f09Ctx) _rae67c4f09Range4() {
	__ractx._rae67c4f09RangeValue5()
	for __ractx.v3, __ractx.v4 = range __ractx.t7 {
		if _rae67c4f09RunLoop(1, func() {
			__ractx._rae67c4f09Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_rae67c4f09Ctx) execute() {
	__ractx._rae67c4f09If1()
	__ractx._rae67c4f09Range4()
	{
		__ractx.t2 = nil
		panic(_rae67c4f09Return)
	}
}

var _rae67c4f09Return = &struct{}{}

type _rae67c4f09Loop struct {
	id        int
	breakLoop bool
}

func _rae67c4f09RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
