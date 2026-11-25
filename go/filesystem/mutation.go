package filesystem

import "reassay/world"

func writeOp(path string, prior, next []byte) world.Op {
	if prior != nil {
		if splice, ok := world.SpliceOp(path, prior, next); ok {
			return splice
		}
	}
	return world.Op{Kind: world.KindRedirect, Path: path, Content: next}
}
func applyOp(w *world.World, op world.Op) (result1 world.Pair, result2 error) {
	__ractx := &_ra4dc66983Ctx{v0: w, v1: op}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra4dc66983RecoverReturn(value)
	}()
	defer func() {
		_ra4dc66983RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4dc66983Ctx struct {
	v0     *world.World
	v1     world.Op
	t2     world.Pair
	t3     error
	v4     world.Op
	v5     error
	v6     world.Pair
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_ra4dc66983Ctx) _ra4dc66983Step1() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Inverse(__ractx.v0)
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Then4() {
	{
		__ractx.t2, __ractx.t3 = world.Pair{}, __ractx.v5
		panic(_ra4dc66983Return)
	}
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983If2() {
	if __ractx._ra4dc66983Cond3() {
		__ractx._ra4dc66983Then4()
	}
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Step5() {
	__ractx.v6 = world.Pair{Forward: __ractx.v1, Inverse: __ractx.v4}
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Cond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983IfInit8() {
	__ractx.v7 = world.Checkpoint([]world.Pair{__ractx.v6})
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Then9() {
	{
		__ractx.t2, __ractx.t3 = world.Pair{}, __ractx.v7
		panic(_ra4dc66983Return)
	}
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983If6() {
	__ractx._ra4dc66983IfInit8()
	if __ractx._ra4dc66983Cond7() {
		__ractx._ra4dc66983Then9()
	}
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Cond11() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983IfInit12() {
	__ractx.v8 = __ractx.v1.Apply(__ractx.v0)
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983Then13() {
	{
		__ractx.t2, __ractx.t3 = world.Pair{}, __ractx.v8
		panic(_ra4dc66983Return)
	}
}
func (__ractx *_ra4dc66983Ctx) _ra4dc66983If10() {
	__ractx._ra4dc66983IfInit12()
	if __ractx._ra4dc66983Cond11() {
		__ractx._ra4dc66983Then13()
	}
}
