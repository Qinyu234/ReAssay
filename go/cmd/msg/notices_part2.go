package main

import (
	"fmt"
	"reassay/agent"
	"reassay/world"
	"time"
)

func _ra501b10baAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra501b10baAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func interruptNotice(interrupt world.Interrupt, interrupted bool) string {
	if !interrupted {
		return ""
	}
	return fmt.Sprintf("the previous run was interrupted before it finished (%s, com"+
		"mand: %s). The world may have changed without a record on th"+
		"e chain, and that kind of change cannot be undone; check the"+" files before acting.",
		interrupt.At.Format("01-02 15:04"), interrupt.Cmd)
}
func atomNote(res agent.Result) (result1 string) {
	__ractx := &_ra1118c806Ctx{v0: res}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra1118c806RecoverReturn(value)
	}()
	defer func() {
		_ra1118c806RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1118c806Ctx struct {
	v0     agent.Result
	t1     string
	v2     string
	defers []func()
}

func (__ractx *_ra1118c806Ctx) _ra1118c806Step1() {
	__ractx.v2 = fmt.Sprintf("exit %d · %s", __ractx.v0.ExitCode, __ractx.v0.Wall.Round(10*time.Millisecond))
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Cond3() bool {
	return len(__ractx.v0.Atoms) > 1
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Step5() {
	__ractx.v2 += fmt.Sprintf(" · %d segments", len(__ractx.v0.Atoms))
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Then4() {
	__ractx._ra1118c806Step5()
}
func (__ractx *_ra1118c806Ctx) _ra1118c806If2() {
	if __ractx._ra1118c806Cond3() {
		__ractx._ra1118c806Then4()
	}
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Cond7() bool {
	return __ractx.v0.Seq > 0
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Step9() {
	__ractx.v2 += fmt.Sprintf(" · chain #%d", __ractx.v0.Seq)
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Then8() {
	__ractx._ra1118c806Step9()
}
func (__ractx *_ra1118c806Ctx) _ra1118c806If6() {
	if __ractx._ra1118c806Cond7() {
		__ractx._ra1118c806Then8()
	}
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Cond11() bool {
	return __ractx.v0.Cwd != ""
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Step13() {
	__ractx.v2 += " · in " + __ractx.v0.Cwd
}
func (__ractx *_ra1118c806Ctx) _ra1118c806Then12() {
	__ractx._ra1118c806Step13()
}
func (__ractx *_ra1118c806Ctx) _ra1118c806If10() {
	if __ractx._ra1118c806Cond11() {
		__ractx._ra1118c806Then12()
	}
}
