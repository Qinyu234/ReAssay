package bash

import (
	"context"
	"errors"
	"reassay/world"
)

func Run(ctx context.Context, w *world.World, atom Atom,
	cwd string, mount Mount) (result1 string, result2 int, result3 []world.Pair, result4 string, result5 error) {
	__ractx := &_ra42451709Ctx{v0: ctx, v1: w, v2: atom, v3: cwd, v4: mount}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		result3 = __ractx.t7
		result4 = __ractx.t8
		result5 = __ractx.t9
		_ra42451709RecoverReturn(value)
	}()
	defer func() {
		_ra42451709RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra42451709Ctx struct {
	v0     context.Context
	v1     *world.World
	v2     Atom
	v3     string
	v4     Mount
	t5     string
	t6     int
	t7     []world.Pair
	t8     string
	t9     error
	v10    *scope
	v11    string
	v12    int
	v13    []world.Pair
	v14    string
	v15    error
	v16    bool
	defers []func()
	t18    []*scope
}

func (__ractx *_ra42451709Ctx) _ra42451709Cond2() bool {
	return __ractx.v2.leave != nil
}
func (__ractx *_ra42451709Ctx) _ra42451709Then3() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = leaveScope(__ractx.v2, __ractx.v3)
		panic(_ra42451709Return)
	}
}
func (__ractx *_ra42451709Ctx) _ra42451709If1() {
	if __ractx._ra42451709Cond2() {
		__ractx._ra42451709Then3()
	}
}
func (__ractx *_ra42451709Ctx) _ra42451709RangeValue5() {
	__ractx.t18 = __ractx.v2.enters
}
func (__ractx *_ra42451709Ctx) _ra42451709Step7() {
	__ractx.v10.base = __ractx.v3
	__ractx.v10.entered = true
}
func (__ractx *_ra42451709Ctx) _ra42451709Loop6() {
	__ractx._ra42451709Step7()
}
func (__ractx *_ra42451709Ctx) _ra42451709Range4() {
	__ractx._ra42451709RangeValue5()
	for _, __ractx.v10 = range __ractx.t18 {
		if _ra42451709RunLoop(1, func() {
			__ractx._ra42451709Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra42451709Ctx) _ra42451709Step8() {
	__ractx.v11, __ractx.v12, __ractx.v13, __ractx.v14,
		__ractx.v15 = execute(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4)
	__ractx.v15 = HideHostRootWorld(__ractx.v1, __ractx.v15)
}
func (__ractx *_ra42451709Ctx) _ra42451709Cond10() bool {
	return __ractx.v2.negate && !errors.Is(__ractx.v15, ErrWorldMayBeDirty)
}
func (__ractx *_ra42451709Ctx) _ra42451709Step12() {
	__ractx.v16 = __ractx.v15 == nil && __ractx.v12 == 0
}
func (__ractx *_ra42451709Ctx) _ra42451709Cond14() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra42451709Ctx) _ra42451709Step16() {
	__ractx.v11 = appendLine(__ractx.v11, __ractx.v15.Error())
	__ractx.v15 = nil
}
