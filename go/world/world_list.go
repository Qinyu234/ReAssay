package world

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (w *World) List() ([]string, error) {
	w.invalidateNames()
	var out []string
	err := w.collect(w.root, &out)
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}
func (w *World) collect(dir string, out *[]string) (result1 error) {
	__ractx := &_raf64cd877Ctx{v0: w, v1: dir, v2: out}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_raf64cd877RecoverReturn(value)
	}()
	defer func() {
		_raf64cd877RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf64cd877Ctx struct {
	v0     *World
	v1     string
	v2     *[]string
	t3     error
	v4     []os.DirEntry
	v5     error
	v6     os.DirEntry
	v7     string
	v8     os.FileInfo
	v9     error
	v10    string
	v11    error
	defers []func()
	t13    []os.DirEntry
}

func (__ractx *_raf64cd877Ctx) _raf64cd877Step1() {
	__ractx.v4, __ractx.v5 = os.ReadDir(__ractx.v1)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then4() {
	{
		__ractx.t3 = __ractx.v5
		panic(_raf64cd877Return)
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If2() {
	if __ractx._raf64cd877Cond3() {
		__ractx._raf64cd877Then4()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877RangeValue6() {
	__ractx.t13 = __ractx.v4
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond9() bool {
	return strings.HasPrefix(__ractx.v6.Name(), ".")
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then10() {
	panic(_raf64cd877Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If8() {
	if __ractx._raf64cd877Cond9() {
		__ractx._raf64cd877Then10()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Step11() {
	__ractx.v7 = filepath.Join(__ractx.v1, __ractx.v6.Name())
	__ractx.v8, __ractx.v9 = os.Lstat(__ractx.v7)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond13() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then14() {
	{
		__ractx.t3 = __ractx.v9
		panic(_raf64cd877Return)
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If12() {
	if __ractx._raf64cd877Cond13() {
		__ractx._raf64cd877Then14()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond16() bool {
	return isLinkInfo(__ractx.v8)
}
