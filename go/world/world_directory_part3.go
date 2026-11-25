package world

import (
	"fmt"
	"os"
)

type _ra21a79e7eCtx struct {
	v0     *World
	v1     string
	t2     error
	v3     string
	v4     error
	v5     os.FileInfo
	defers []func()
}

func (__ractx *_ra21a79e7eCtx) _ra21a79e7eStep1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eThen4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra21a79e7eReturn)
	}
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eIf2() {
	if __ractx._ra21a79e7eCond3() {
		__ractx._ra21a79e7eThen4()
	}
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eStep5() {
	__ractx.v5, __ractx.v4 = os.Lstat(__ractx.v3)
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eThen8() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra21a79e7eReturn)
	}
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eIf6() {
	if __ractx._ra21a79e7eCond7() {
		__ractx._ra21a79e7eThen8()
	}
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eCond10() bool {
	return !__ractx.v5.IsDir()
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eThen11() {
	{
		__ractx.t2 = fmt.Errorf("rmdir %s: Not a directory", __ractx.v1)
		panic(_ra21a79e7eReturn)
	}
}
func (__ractx *_ra21a79e7eCtx) _ra21a79e7eIf9() {
	if __ractx._ra21a79e7eCond10() {
		__ractx._ra21a79e7eThen11()
	}
}
func (__ractx *_ra21a79e7eCtx) execute() {
	{
		deferFn := __ractx.v0.invalidateNames
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra21a79e7eStep1()
	__ractx._ra21a79e7eIf2()
	__ractx._ra21a79e7eStep5()
	__ractx._ra21a79e7eIf6()
	__ractx._ra21a79e7eIf9()
	{
		__ractx.t2 = os.Remove(__ractx.v3)
		panic(_ra21a79e7eReturn)
	}
}

var _ra21a79e7eReturn = &struct{}{}

type _ra21a79e7eLoop struct {
	id        int
	breakLoop bool
}

func _ra21a79e7eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
