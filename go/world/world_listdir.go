package world

import (
	"errors"
	"io/fs"
	"os"
)

func (w *World) ListDir(relative string) (result1 []string, result2 error) {
	__ractx := &_ra34a3272eCtx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra34a3272eRecoverReturn(value)
	}()
	defer func() {
		_ra34a3272eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra34a3272eCtx struct {
	v0     *World
	v1     string
	t2     []string
	t3     error
	v4     string
	v5     string
	v6     error
	v7     os.FileInfo
	v8     []os.DirEntry
	v9     error
	v10    []string
	v11    os.DirEntry
	v12    string
	defers []func()
	t14    []os.DirEntry
}

func (__ractx *_ra34a3272eCtx) _ra34a3272eStep1() {
	__ractx.v0.invalidateNames()
	__ractx.v4 = __ractx.v0.root
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond3() bool {
	return __ractx.v1 != ""
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep5() {
	__ractx.v5, __ractx.v6 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond10() bool {
	return errors.Is(__ractx.v6, fs.ErrNotExist)
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen11() {
	{
		__ractx.t2, __ractx.t3 = nil, nil
		panic(_ra34a3272eReturn)
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf9() {
	if __ractx._ra34a3272eCond10() {
		__ractx._ra34a3272eThen11()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen8() {
	__ractx._ra34a3272eIf9()
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v6
		panic(_ra34a3272eReturn)
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf6() {
	if __ractx._ra34a3272eCond7() {
		__ractx._ra34a3272eThen8()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep12() {
	__ractx.v7, __ractx.v6 = os.Lstat(__ractx.v5)
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond14() bool {
	return __ractx.v6 != nil || !__ractx.v7.IsDir()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen15() {
	{
		__ractx.t2, __ractx.t3 = nil, nil
		panic(_ra34a3272eReturn)
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf13() {
	if __ractx._ra34a3272eCond14() {
		__ractx._ra34a3272eThen15()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep16() {
	__ractx.v4 = __ractx.v5
}
