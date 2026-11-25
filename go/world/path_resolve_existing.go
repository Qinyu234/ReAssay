package world

import (
	"os"
	"path/filepath"
)

func (w *World) resolveExisting(current, part string, last bool,
	info os.FileInfo) (result1 string, result2 bool, result3 error) {
	__ractx := &_ra18b035a1Ctx{v0: w, v1: current, v2: part, v3: last, v4: info}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		result3 = __ractx.t7
		_ra18b035a1RecoverReturn(value)
	}()
	defer func() {
		_ra18b035a1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra18b035a1Ctx struct {
	v0     *World
	v1     string
	v2     string
	v3     bool
	v4     os.FileInfo
	t5     string
	t6     bool
	t7     error
	v8     *cachedNames
	v9     error
	v10    bool
	v11    string
	defers []func()
}

func (__ractx *_ra18b035a1Ctx) _ra18b035a1Step1() {
	__ractx.v8, __ractx.v9 = __ractx.v0.directoryNames(__ractx.v1)
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Cond3() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Then4() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = "", false, __ractx.v9
		panic(_ra18b035a1Return)
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1If2() {
	if __ractx._ra18b035a1Cond3() {
		__ractx._ra18b035a1Then4()
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Step5() {
	__ractx.v10, __ractx.v11 = __ractx.v8.lookup(__ractx.v2)
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Cond7() bool {
	return !__ractx.v10
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Then8() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = "", false, caseCollision(__ractx.v2, __ractx.v11)
		panic(_ra18b035a1Return)
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1If6() {
	if __ractx._ra18b035a1Cond7() {
		__ractx._ra18b035a1Then8()
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Cond10() bool {
	return isLinkInfo(__ractx.v4)
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Then11() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = "", false, linkError(__ractx.v2)
		panic(_ra18b035a1Return)
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1If9() {
	if __ractx._ra18b035a1Cond10() {
		__ractx._ra18b035a1Then11()
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Cond13() bool {
	return __ractx.v3
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Cond16() bool {
	return __ractx.v4.IsDir() || __ractx.v4.Mode().IsRegular()
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Then17() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = filepath.Join(__ractx.v1, __ractx.v2), true, nil
		panic(_ra18b035a1Return)
	}
}
