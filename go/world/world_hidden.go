package world

import (
	"fmt"
	"os"
)

func requireRealDir(path string) (result1 error) {
	__ractx := &_raf4d8b582Ctx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf4d8b582RecoverReturn(value)
	}()
	defer func() {
		_raf4d8b582RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf4d8b582Ctx struct {
	v0     string
	t1     error
	v2     os.FileInfo
	v3     error
	defers []func()
}

func (__ractx *_raf4d8b582Ctx) _raf4d8b582Step1() {
	__ractx.v2, __ractx.v3 = os.Lstat(__ractx.v0)
}
func (__ractx *_raf4d8b582Ctx) _raf4d8b582Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf4d8b582Ctx) _raf4d8b582Then4() {
	{
		__ractx.t1 = __ractx.v3
		panic(_raf4d8b582Return)
	}
}
func (__ractx *_raf4d8b582Ctx) _raf4d8b582If2() {
	if __ractx._raf4d8b582Cond3() {
		__ractx._raf4d8b582Then4()
	}
}
func (__ractx *_raf4d8b582Ctx) _raf4d8b582Cond6() bool {
	return isLinkInfo(__ractx.v2) || !__ractx.v2.IsDir()
}
func (__ractx *_raf4d8b582Ctx) _raf4d8b582Then7() {
	{
		__ractx.t1 = fmt.Errorf("%w: %s must be a real directory, not a link", ErrEscapes, __ractx.v0)
		panic(_raf4d8b582Return)
	}
}
func (__ractx *_raf4d8b582Ctx) _raf4d8b582If5() {
	if __ractx._raf4d8b582Cond6() {
		__ractx._raf4d8b582Then7()
	}
}
func (__ractx *_raf4d8b582Ctx) execute() {
	__ractx._raf4d8b582Step1()
	__ractx._raf4d8b582If2()
	__ractx._raf4d8b582If5()
	{
		__ractx.t1 = nil
		panic(_raf4d8b582Return)
	}
}

var _raf4d8b582Return = &struct{}{}

type _raf4d8b582Loop struct {
	id        int
	breakLoop bool
}

func _raf4d8b582RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf4d8b582RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf4d8b582Return {
		panic(value)
	}
}
func _raf4d8b582RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf4d8b582RecoverLoop(id, recover())
	}()
	fn()
	return
}
