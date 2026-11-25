package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (__ractx *_racc84ba97Ctx) _racc84ba97Step13() {
	__ractx.v7 = filepath.Join(__ractx.v6, StateDir)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Cond15() bool {
	return __ractx.v8 != nil && !errors.Is(__ractx.v8, fs.ErrNotExist)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97IfInit16() {
	__ractx.v8 = requireRealDir(__ractx.v7)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Then17() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_racc84ba97Return)
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97If14() {
	__ractx._racc84ba97IfInit16()
	if __ractx._racc84ba97Cond15() {
		__ractx._racc84ba97Then17()
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Step18() {
	__ractx.v9 = &World{root: __ractx.v6, state: __ractx.v7,
		hidden:  filepath.Join(__ractx.v6, StateDir, "hidden"),
		objects: openObjects(filepath.Join(__ractx.v6, StateDir)), names: make(map[string]*cachedNames)}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Cond20() bool {
	return __ractx.v10 != nil
}
func (__ractx *_racc84ba97Ctx) _racc84ba97IfInit21() {
	__ractx.v10 = os.MkdirAll(__ractx.v9.hidden, 0o755)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Then22() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v10
		panic(_racc84ba97Return)
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97If19() {
	__ractx._racc84ba97IfInit21()
	if __ractx._racc84ba97Cond20() {
		__ractx._racc84ba97Then22()
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Cond24() bool {
	return __ractx.v11 != nil
}
func (__ractx *_racc84ba97Ctx) _racc84ba97IfInit25() {
	__ractx.v11 = requireRealDir(__ractx.v9.hidden)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Then26() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v11
		panic(_racc84ba97Return)
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97If23() {
	__ractx._racc84ba97IfInit25()
	if __ractx._racc84ba97Cond24() {
		__ractx._racc84ba97Then26()
	}
}
func (__ractx *_racc84ba97Ctx) execute() {
	__ractx._racc84ba97Step1()
	__ractx._racc84ba97If2()
	__ractx._racc84ba97If5()
	__ractx._racc84ba97Step9()
	__ractx._racc84ba97If10()
	__ractx._racc84ba97Step13()
	__ractx._racc84ba97If14()
	__ractx._racc84ba97Step18()
	__ractx._racc84ba97If19()
	__ractx._racc84ba97If23()
	{
		__ractx.t1, __ractx.t2 = __ractx.v9, nil
		panic(_racc84ba97Return)
	}
}

var _racc84ba97Return = &struct{}{}

type _racc84ba97Loop struct {
	id        int
	breakLoop bool
}
