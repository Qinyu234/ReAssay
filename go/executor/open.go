package executor

import (
	"errors"
	"fmt"
	"reassay/bash"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/kernel"
	"reassay/perm"
	"time"
)

func Open(cfg Config) (result1 *Executor, result2 error) {
	__ractx := &_ra81cb43feCtx{v0: cfg}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra81cb43feRecoverReturn(value)
	}()
	defer func() {
		_ra81cb43feRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra81cb43feCtx struct {
	v0     Config
	t1     *Executor
	t2     error
	v3     *kernel.K
	v4     error
	v5     bash.Mount
	v6     *filesystem.Manager
	v7     *hlc.Clock
	v8     func() time.Time
	v9     *Executor
	v10    perm.Capability
	defers []func()
}

func (__ractx *_ra81cb43feCtx) _ra81cb43feCond2() bool {
	return __ractx.v0.Root == ""
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen3() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("executor: world root is required")
		panic(_ra81cb43feReturn)
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feIf1() {
	if __ractx._ra81cb43feCond2() {
		__ractx._ra81cb43feThen3()
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep4() {
	__ractx.v3, __ractx.v4 = kernel.Open(__ractx.v0.Root)
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen7() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("executor: open kernel: %w", __ractx.v4)
		panic(_ra81cb43feReturn)
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feIf5() {
	if __ractx._ra81cb43feCond6() {
		__ractx._ra81cb43feThen7()
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep8() {
	__ractx.v5, __ractx.v4 = resolveMount(__ractx.v0.Owner, __ractx.v0.Project, __ractx.v0.Root)
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feCond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen11() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("executor: %w", __ractx.v4)
		panic(_ra81cb43feReturn)
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feIf9() {
	if __ractx._ra81cb43feCond10() {
		__ractx._ra81cb43feThen11()
	}
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feStep12() {
	__ractx.v6, __ractx.v4 = filesystem.New(__ractx.v3.World(), __ractx.v3.Chain(), __ractx.v5)
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feCond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra81cb43feCtx) _ra81cb43feThen15() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("executor: cannot start FS manager: %w", __ractx.v4)
		panic(_ra81cb43feReturn)
	}
}
