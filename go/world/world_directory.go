package world

import (
	"errors"
	"io/fs"
	"os"
)

func (w *World) CreateDir(relative string) (result1 error) {
	__ractx := &_rabc36b8a4Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rabc36b8a4RecoverReturn(value)
	}()
	defer func() {
		_rabc36b8a4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabc36b8a4Ctx struct {
	v0     *World
	v1     string
	t2     error
	v3     string
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Cond6() bool {
	return errors.Is(__ractx.v4, ErrCaseCollision)
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Then7() {
	{
		__ractx.t2 = __ractx.v4
		panic(_rabc36b8a4Return)
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4If5() {
	if __ractx._rabc36b8a4Cond6() {
		__ractx._rabc36b8a4Then7()
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Cond9() bool {
	return errors.Is(__ractx.v4, fs.ErrNotExist)
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Then10() {
	{
		__ractx.t2 = mkdirParentError(__ractx.v1)
		panic(_rabc36b8a4Return)
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4If8() {
	if __ractx._rabc36b8a4Cond9() {
		__ractx._rabc36b8a4Then10()
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Then4() {
	__ractx._rabc36b8a4If5()
	__ractx._rabc36b8a4If8()
	{
		__ractx.t2 = __ractx.v4
		panic(_rabc36b8a4Return)
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4If2() {
	if __ractx._rabc36b8a4Cond3() {
		__ractx._rabc36b8a4Then4()
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4IfInit13() {
	__ractx.v5 = os.Mkdir(__ractx.v3, 0o755)
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Cond16() bool {
	return errors.Is(__ractx.v5, fs.ErrNotExist)
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4Then17() {
	{
		__ractx.t2 = mkdirParentError(__ractx.v1)
		panic(_rabc36b8a4Return)
	}
}
func (__ractx *_rabc36b8a4Ctx) _rabc36b8a4If15() {
	if __ractx._rabc36b8a4Cond16() {
		__ractx._rabc36b8a4Then17()
	}
}
