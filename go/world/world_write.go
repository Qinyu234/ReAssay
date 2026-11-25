package world

import (
	"os"
	"path/filepath"
)

func writeAtomically(path string, content []byte) (err error) {
	__ractx := &_rafe68e93aCtx{v0: path, v1: content}
	defer func() {
		value := recover()
		err = __ractx.v2
		_rafe68e93aRecoverReturn(value)
	}()
	defer func() {
		_rafe68e93aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafe68e93aCtx struct {
	v0     string
	v1     []byte
	v2     error
	v3     *os.File
	v4     string
	v5     *os.File
	v6     error
	defers []func()
}

func (__ractx *_rafe68e93aCtx) _rafe68e93aStep1() {
	__ractx.v3, __ractx.v2 = os.CreateTemp(filepath.Dir(__ractx.v0), ".reassay-write-*")
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aThen4() {
	{
		__ractx.v2 = __ractx.v2
		panic(_rafe68e93aReturn)
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf2() {
	if __ractx._rafe68e93aCond3() {
		__ractx._rafe68e93aThen4()
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aStep5() {
	__ractx.v4 = __ractx.v3.Name()
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond7() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIfInit8() {
	_, __ractx.v2 = __ractx.v3.Write(__ractx.v1)
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aThen9() {
	{
		__ractx.v2 = __ractx.v2
		panic(_rafe68e93aReturn)
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf6() {
	__ractx._rafe68e93aIfInit8()
	if __ractx._rafe68e93aCond7() {
		__ractx._rafe68e93aThen9()
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond11() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIfInit12() {
	__ractx.v2 = __ractx.v3.Sync()
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aThen13() {
	{
		__ractx.v2 = __ractx.v2
		panic(_rafe68e93aReturn)
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf10() {
	__ractx._rafe68e93aIfInit12()
	if __ractx._rafe68e93aCond11() {
		__ractx._rafe68e93aThen13()
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond15() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIfInit16() {
	__ractx.v2 = __ractx.v3.Close()
}
