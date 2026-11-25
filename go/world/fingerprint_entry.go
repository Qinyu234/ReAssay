package world

import (
	"fmt"
	"io/fs"
)

func fingerprintEntry(paths map[string]string, path, relative string, entry fs.DirEntry) (result1 error) {
	__ractx := &_ra82790c6Ctx{v0: paths, v1: path, v2: relative, v3: entry}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra82790c6RecoverReturn(value)
	}()
	defer func() {
		_ra82790c6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra82790c6Ctx struct {
	v0     map[string]string
	v1     string
	v2     string
	v3     fs.DirEntry
	t4     error
	v5     fs.FileInfo
	v6     error
	v7     uint64
	v8     error
	v9     []byte
	defers []func()
}

func (__ractx *_ra82790c6Ctx) _ra82790c6Step1() {
	__ractx.v5, __ractx.v6 = __ractx.v3.Info()
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Cond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Then4() {
	{
		__ractx.t4 = fmt.Errorf("read %s: %w", __ractx.v2, __ractx.v6)
		panic(_ra82790c6Return)
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6If2() {
	if __ractx._ra82790c6Cond3() {
		__ractx._ra82790c6Then4()
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Case6() bool {
	return __ractx.v5.IsDir()
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Step8() {
	__ractx.v0[__ractx.v2+"/"] = emptyDigest
}
func (__ractx *_ra82790c6Ctx) _ra82790c6CaseBody7() {
	__ractx._ra82790c6Step8()
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Case9() bool {
	return __ractx.v5.Mode().IsRegular()
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Step11() {
	__ractx.v7, __ractx.v8 = linkCount(__ractx.v1, __ractx.v5)
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Cond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Then14() {
	{
		__ractx.t4 = fmt.Errorf("read link count of %s: %w", __ractx.v2, __ractx.v8)
		panic(_ra82790c6Return)
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6If12() {
	if __ractx._ra82790c6Cond13() {
		__ractx._ra82790c6Then14()
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Cond16() bool {
	return __ractx.v7 > 1
}
func (__ractx *_ra82790c6Ctx) _ra82790c6Then17() {
	{
		__ractx.t4 = fmt.Errorf("state file %s has %d hard links: its bytes also live outside"+
			" the world, so the fingerprint cannot guarantee it is not re"+"written afterwards", __ractx.v2, __ractx.v7)
		panic(_ra82790c6Return)
	}
}
func (__ractx *_ra82790c6Ctx) _ra82790c6If15() {
	if __ractx._ra82790c6Cond16() {
		__ractx._ra82790c6Then17()
	}
}
