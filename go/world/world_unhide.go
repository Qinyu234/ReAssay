package world

import (
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (w *World) Blob(digest []byte) ([]byte, bool, error) {
	return w.objects.get(hex.EncodeToString(digest))
}
func (w *World) resolveUnderExistingParent(relative string) (string, error) {
	return w.resolve(relative, false)
}
func (w *World) Unhide(relative string) (result1 error) {
	__ractx := &_rad2817d24Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rad2817d24RecoverReturn(value)
	}()
	defer func() {
		_rad2817d24RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad2817d24Ctx struct {
	v0     *World
	v1     string
	t2     error
	v3     string
	v4     error
	v5     string
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_rad2817d24Ctx) _rad2817d24Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.resolveUnderExistingParent(__ractx.v1)
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Then4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_rad2817d24Return)
	}
}
func (__ractx *_rad2817d24Ctx) _rad2817d24If2() {
	if __ractx._rad2817d24Cond3() {
		__ractx._rad2817d24Then4()
	}
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Step5() {
	__ractx.v5 = filepath.Join(__ractx.v0.hidden, filepath.FromSlash(__ractx.v1))
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Cond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad2817d24Ctx) _rad2817d24IfInit8() {
	__ractx.v6 = os.Rename(__ractx.v5, __ractx.v3)
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Cond11() bool {
	return errors.Is(__ractx.v6, fs.ErrNotExist)
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Then12() {
	{
		__ractx.t2 = nil
		panic(_rad2817d24Return)
	}
}
func (__ractx *_rad2817d24Ctx) _rad2817d24If10() {
	if __ractx._rad2817d24Cond11() {
		__ractx._rad2817d24Then12()
	}
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Cond14() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad2817d24Ctx) _rad2817d24IfInit15() {
	__ractx.v7 = copyFile(__ractx.v5, __ractx.v3)
}
func (__ractx *_rad2817d24Ctx) _rad2817d24Then16() {
	{
		__ractx.t2 = __ractx.v7
		panic(_rad2817d24Return)
	}
}
func (__ractx *_rad2817d24Ctx) _rad2817d24If13() {
	__ractx._rad2817d24IfInit15()
	if __ractx._rad2817d24Cond14() {
		__ractx._rad2817d24Then16()
	}
}
