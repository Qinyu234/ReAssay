package world

import "os"

func checkRegular(path string) (result1 error) {
	__ractx := &_rafbe6e84dCtx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafbe6e84dRecoverReturn(value)
	}()
	defer func() {
		_rafbe6e84dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafbe6e84dCtx struct {
	v0     string
	t1     error
	v2     os.FileInfo
	v3     error
	v4     uint64
	defers []func()
}

func (__ractx *_rafbe6e84dCtx) _rafbe6e84dStep1() {
	__ractx.v2, __ractx.v3 = os.Lstat(__ractx.v0)
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dThen4() {
	{
		__ractx.t1 = __ractx.v3
		panic(_rafbe6e84dReturn)
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dIf2() {
	if __ractx._rafbe6e84dCond3() {
		__ractx._rafbe6e84dThen4()
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dCond6() bool {
	return !__ractx.v2.Mode().IsRegular() || isLinkInfo(__ractx.v2)
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dThen7() {
	{
		__ractx.t1 = ErrNotRegular
		panic(_rafbe6e84dReturn)
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dIf5() {
	if __ractx._rafbe6e84dCond6() {
		__ractx._rafbe6e84dThen7()
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dStep8() {
	__ractx.v4, __ractx.v3 = linkCount(__ractx.v0, __ractx.v2)
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dCond10() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dThen11() {
	{
		__ractx.t1 = __ractx.v3
		panic(_rafbe6e84dReturn)
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dIf9() {
	if __ractx._rafbe6e84dCond10() {
		__ractx._rafbe6e84dThen11()
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dCond13() bool {
	return __ractx.v4 > 1
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dThen14() {
	{
		__ractx.t1 = ErrNotRegular
		panic(_rafbe6e84dReturn)
	}
}
func (__ractx *_rafbe6e84dCtx) _rafbe6e84dIf12() {
	if __ractx._rafbe6e84dCond13() {
		__ractx._rafbe6e84dThen14()
	}
}
