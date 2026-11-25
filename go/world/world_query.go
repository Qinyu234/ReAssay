package world

import (
	"errors"
	"io/fs"
	"os"
)

func (w *World) IsDir(relative string) (result1 bool, result2 error) {
	__ractx := &_ra401d42fdCtx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra401d42fdRecoverReturn(value)
	}()
	defer func() {
		_ra401d42fdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra401d42fdCtx struct {
	v0     *World
	v1     string
	t2     bool
	t3     error
	v4     string
	v5     error
	v6     os.FileInfo
	defers []func()
}

func (__ractx *_ra401d42fdCtx) _ra401d42fdStep1() {
	__ractx.v4, __ractx.v5 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdCond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdCond6() bool {
	return errors.Is(__ractx.v5, fs.ErrNotExist)
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdThen7() {
	{
		__ractx.t2, __ractx.t3 = false, nil
		panic(_ra401d42fdReturn)
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdIf5() {
	if __ractx._ra401d42fdCond6() {
		__ractx._ra401d42fdThen7()
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdThen4() {
	__ractx._ra401d42fdIf5()
	{
		__ractx.t2, __ractx.t3 = false, __ractx.v5
		panic(_ra401d42fdReturn)
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdIf2() {
	if __ractx._ra401d42fdCond3() {
		__ractx._ra401d42fdThen4()
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdStep8() {
	__ractx.v6, __ractx.v5 = os.Lstat(__ractx.v4)
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdCond10() bool {
	return errors.Is(__ractx.v5, fs.ErrNotExist)
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdThen11() {
	{
		__ractx.t2, __ractx.t3 = false, nil
		panic(_ra401d42fdReturn)
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdIf9() {
	if __ractx._ra401d42fdCond10() {
		__ractx._ra401d42fdThen11()
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdCond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdThen14() {
	{
		__ractx.t2, __ractx.t3 = false, __ractx.v5
		panic(_ra401d42fdReturn)
	}
}
func (__ractx *_ra401d42fdCtx) _ra401d42fdIf12() {
	if __ractx._ra401d42fdCond13() {
		__ractx._ra401d42fdThen14()
	}
}
