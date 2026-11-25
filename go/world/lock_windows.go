package world

import (
	"fmt"
	"syscall"
	"time"
)

func (l *fileLock) acquire(timeout time.Duration) (result1 error) {
	__ractx := &_raa495ab8bCtx{v0: l, v1: timeout}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raa495ab8bRecoverReturn(value)
	}()
	defer func() {
		_raa495ab8bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa495ab8bCtx struct {
	v0     *fileLock
	v1     time.Duration
	t2     error
	v3     *uint16
	v4     error
	v5     time.Time
	v6     syscall.Handle
	v7     error
	defers []func()
}

func (__ractx *_raa495ab8bCtx) _raa495ab8bStep1() {
	__ractx.v3, __ractx.v4 = syscall.UTF16PtrFromString(__ractx.v0.path)
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bThen4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_raa495ab8bReturn)
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bIf2() {
	if __ractx._raa495ab8bCond3() {
		__ractx._raa495ab8bThen4()
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bStep5() {
	__ractx.v5 = time.Now().Add(__ractx.v1)
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bStep8() {
	__ractx.v6, __ractx.v7 = syscall.CreateFile(__ractx.v3,
		genericRead|genericWrite, fileShareRead, nil, openAlways, fileAttrNormal, 0)
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bCond10() bool {
	return __ractx.v7 == nil
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bStep12() {
	__ractx.v0.h, __ractx.v0.held = __ractx.v6, true
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bThen11() {
	__ractx._raa495ab8bStep12()
	{
		__ractx.t2 = nil
		panic(_raa495ab8bReturn)
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bIf9() {
	if __ractx._raa495ab8bCond10() {
		__ractx._raa495ab8bThen11()
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bCond14() bool {
	return __ractx.v7 != sharingViolation
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bThen15() {
	{
		__ractx.t2 = fmt.Errorf("open lock file %s: %w", __ractx.v0.path, __ractx.v7)
		panic(_raa495ab8bReturn)
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bIf13() {
	if __ractx._raa495ab8bCond14() {
		__ractx._raa495ab8bThen15()
	}
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bCond17() bool {
	return time.Now().After(__ractx.v5)
}
func (__ractx *_raa495ab8bCtx) _raa495ab8bThen18() {
	{
		__ractx.t2 = fmt.Errorf("timed out waiting for lock %s (%s): another process is writing", __ractx.v0.path, __ractx.v1)
		panic(_raa495ab8bReturn)
	}
}
