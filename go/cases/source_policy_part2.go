package cases

import (
	"fmt"
	"path/filepath"
)

func (__ractx *_ra4d407d85Ctx) _ra4d407d85Cond12() bool {
	return !sourceExtensions[filepath.Ext(__ractx.v1)]
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Then13() {
	{
		__ractx.t2 = nil
		panic(_ra4d407d85Return)
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85If11() {
	if __ractx._ra4d407d85Cond12() {
		__ractx._ra4d407d85Then13()
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Step14() {
	__ractx.v5, __ractx.v4 = hasSourceComment(__ractx.v0, __ractx.v3)
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Cond16() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Then17() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra4d407d85Return)
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85If15() {
	if __ractx._ra4d407d85Cond16() {
		__ractx._ra4d407d85Then17()
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Cond19() bool {
	return __ractx.v5
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Then20() {
	{
		__ractx.t2 = fmt.Errorf("%s: source comments are not allowed", __ractx.v0)
		panic(_ra4d407d85Return)
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85If18() {
	if __ractx._ra4d407d85Cond19() {
		__ractx._ra4d407d85Then20()
	}
}
func (__ractx *_ra4d407d85Ctx) execute() {
	__ractx._ra4d407d85Step1()
	__ractx._ra4d407d85If2()
	__ractx._ra4d407d85If5()
	__ractx._ra4d407d85If8()
	__ractx._ra4d407d85If11()
	__ractx._ra4d407d85Step14()
	__ractx._ra4d407d85If15()
	__ractx._ra4d407d85If18()
	{
		__ractx.t2 = nil
		panic(_ra4d407d85Return)
	}
}

var _ra4d407d85Return = &struct{}{}

type _ra4d407d85Loop struct {
	id        int
	breakLoop bool
}

func _ra4d407d85RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4d407d85RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4d407d85Return {
		panic(value)
	}
}
func _ra4d407d85RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4d407d85RecoverLoop(id, recover())
	}()
	fn()
	return
}
