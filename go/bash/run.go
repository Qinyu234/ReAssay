package bash

import "reassay/world"

func exec(w *world.World, s *step, cwd string, mount Mount) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_ra4e35c500Ctx{v0: w, v1: s, v2: cwd, v3: mount}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		result3 = __ractx.t6
		_ra4e35c500RecoverReturn(value)
	}()
	defer func() {
		_ra4e35c500RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4e35c500Ctx struct {
	v0     *world.World
	v1     *step
	v2     string
	v3     Mount
	t4     string
	t5     []world.Pair
	t6     error
	v7     string
	v8     string
	v9     string
	v10    string
	v11    error
	v12    step
	v13    string
	v14    []world.Pair
	v15    error
	v16    world.Pair
	v17    *step
	v18    error
	v19    bool
	v20    error
	v21    error
	v22    world.Pair
	v23    world.Pair
	v24    error
	v25    error
	v26    world.Pair
	v27    error
	v28    world.Pair
	v29    error
	v30    world.Pair
	v31    error
	v32    world.Pair
	v33    error
	v34    []world.Pair
	v35    error
	v36    []world.Pair
	v37    error
	defers []func()
	t39    stepKind
}

func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step1() {
	__ractx.v7 = __ractx.v1.redirect
	__ractx.v8 = __ractx.v1.path
	__ractx.v9 = __ractx.v1.dst
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond3() bool {
	return __ractx.v1.redirect != ""
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step5() {
	__ractx.v10, __ractx.v11 = __ractx.v3.Relative(__ractx.v2, __ractx.v1.redirect, __ractx.v7)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond7() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then8() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v11
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If6() {
	if __ractx._ra4e35c500Cond7() {
		__ractx._ra4e35c500Then8()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step9() {
	__ractx.v12 = *__ractx.v1
	__ractx.v12.redirect = ""
	__ractx.v12.appendTo = false
	__ractx.v13, __ractx.v14, __ractx.v11 = exec(__ractx.v0, &__ractx.v12, __ractx.v2, __ractx.v3)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond11() bool {
	return __ractx.v11 != nil
}
