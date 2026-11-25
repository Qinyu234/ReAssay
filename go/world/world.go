package world

import (
	"os"
	"path/filepath"
	"sync"
)

const StateDir = ".reassay"

type World struct {
	root    string
	state   string
	hidden  string
	objects *objectStore
	nameMu  sync.Mutex
	names   map[string]*cachedNames
}

func Open(root string) (result1 *World, result2 error) {
	__ractx := &_racc84ba97Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_racc84ba97RecoverReturn(value)
	}()
	defer func() {
		_racc84ba97RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racc84ba97Ctx struct {
	v0     string
	t1     *World
	t2     error
	v3     string
	v4     error
	v5     error
	v6     string
	v7     string
	v8     error
	v9     *World
	v10    error
	v11    error
	defers []func()
}

func (__ractx *_racc84ba97Ctx) _racc84ba97Step1() {
	__ractx.v3, __ractx.v4 = filepath.Abs(__ractx.v0)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_racc84ba97Return)
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97If2() {
	if __ractx._racc84ba97Cond3() {
		__ractx._racc84ba97Then4()
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_racc84ba97Ctx) _racc84ba97IfInit7() {
	__ractx.v5 = os.MkdirAll(__ractx.v3, 0o755)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Then8() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v5
		panic(_racc84ba97Return)
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97If5() {
	__ractx._racc84ba97IfInit7()
	if __ractx._racc84ba97Cond6() {
		__ractx._racc84ba97Then8()
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Step9() {
	__ractx.v6, __ractx.v4 = filepath.EvalSymlinks(__ractx.v3)
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_racc84ba97Ctx) _racc84ba97Then12() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_racc84ba97Return)
	}
}
func (__ractx *_racc84ba97Ctx) _racc84ba97If10() {
	if __ractx._racc84ba97Cond11() {
		__ractx._racc84ba97Then12()
	}
}
