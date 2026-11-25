package kernel

import (
	"fmt"
	"reassay/world"
)

func (k *K) abort(pairs []world.Pair, cause error) (result1 error) {
	__ractx := &_raac5d2735Ctx{v0: k, v1: pairs, v2: cause}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_raac5d2735RecoverReturn(value)
	}()
	defer func() {
		_raac5d2735RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raac5d2735Ctx struct {
	v0     *K
	v1     []world.Pair
	v2     error
	t3     error
	v4     int
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_raac5d2735Ctx) _raac5d2735Init2() {
	__ractx.v4 = len(__ractx.v1) - 1
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Cond3() bool {
	return __ractx.v4 >= 0
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raac5d2735Ctx) _raac5d2735IfInit7() {
	__ractx.v5 = __ractx.v1[__ractx.v4].Inverse.Apply(__ractx.v0.world)
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Then8() {
	{
		__ractx.t3 = fmt.Errorf("%w; rolling back item %d failed: %v (interrupt marker left behind)",
			__ractx.v2, __ractx.v4+1, __ractx.v5)
		panic(_raac5d2735Return)
	}
}
func (__ractx *_raac5d2735Ctx) _raac5d2735If5() {
	__ractx._raac5d2735IfInit7()
	if __ractx._raac5d2735Cond6() {
		__ractx._raac5d2735Then8()
	}
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Loop4() {
	__ractx._raac5d2735If5()
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Post9() {
	__ractx.v4--
}
func (__ractx *_raac5d2735Ctx) _raac5d2735For1() {
	__ractx._raac5d2735Init2()
	for __ractx._raac5d2735Cond3() {
		if _raac5d2735RunLoop(1, func() {
			__ractx._raac5d2735Loop4()
		}) {
			return
		}
		__ractx._raac5d2735Post9()
	}
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Cond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raac5d2735Ctx) _raac5d2735IfInit12() {
	__ractx.v6 = __ractx.v0.chain.End()
}
func (__ractx *_raac5d2735Ctx) _raac5d2735Then13() {
	{
		__ractx.t3 = fmt.Errorf("%w (the world was rolled back, but the marker could not be removed: %v)",
			__ractx.v2, __ractx.v6)
		panic(_raac5d2735Return)
	}
}
func (__ractx *_raac5d2735Ctx) _raac5d2735If10() {
	__ractx._raac5d2735IfInit12()
	if __ractx._raac5d2735Cond11() {
		__ractx._raac5d2735Then13()
	}
}
func (__ractx *_raac5d2735Ctx) execute() {
	__ractx._raac5d2735For1()
	__ractx._raac5d2735If10()
	{
		__ractx.t3 = __ractx.v2
		panic(_raac5d2735Return)
	}
}

var _raac5d2735Return = &struct{}{}
