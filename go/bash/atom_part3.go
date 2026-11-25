package bash

import (
	"context"
	"reassay/world"
)

func _ra42451709LoopMatches(signal _ra42451709Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra42451709All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra42451709Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func execute(ctx context.Context, w *world.World, atom Atom,
	cwd string, mount Mount) (result1 string, result2 int, result3 []world.Pair, result4 string, result5 error) {
	__ractx := &_rad995b200Ctx{v0: ctx, v1: w, v2: atom, v3: cwd, v4: mount}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		result3 = __ractx.t7
		result4 = __ractx.t8
		result5 = __ractx.t9
		_rad995b200RecoverReturn(value)
	}()
	defer func() {
		_rad995b200RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad995b200Ctx struct {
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
	v10    string
	v11    error
	v12    Layer
	v13    string
	v14    bool
	v15    string
	v16    int
	v17    []world.Pair
	v18    error
	v19    string
	v20    []world.Pair
	v21    error
	defers []func()
}

func (__ractx *_rad995b200Ctx) _rad995b200Cond2() bool {
	return __ractx.v2.Step != nil && __ractx.v2.Step.kind == stepCd
}
func (__ractx *_rad995b200Ctx) _rad995b200Step4() {
	__ractx.v10, __ractx.v11 = changeDir(__ractx.v1, __ractx.v4, __ractx.v2.Step.path, __ractx.v3)
}
func (__ractx *_rad995b200Ctx) _rad995b200Then3() {
	__ractx._rad995b200Step4()
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 0, nil, __ractx.v10, __ractx.v11
		panic(_rad995b200Return)
	}
}
func (__ractx *_rad995b200Ctx) _rad995b200If1() {
	if __ractx._rad995b200Cond2() {
		__ractx._rad995b200Then3()
	}
}
func (__ractx *_rad995b200Ctx) _rad995b200Cond6() bool {
	return __ractx.v2.External != nil
}
func (__ractx *_rad995b200Ctx) _rad995b200Step8() {
	__ractx.v12, __ractx.v13, __ractx.v14 = __ractx.v4.Locate(__ractx.v3)
}
func (__ractx *_rad995b200Ctx) _rad995b200Cond10() bool {
	return !__ractx.v14 || __ractx.v12 != LayerTree
}
func (__ractx *_rad995b200Ctx) _rad995b200Then11() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = "", 1, nil, __ractx.v3, noSuch(__ractx.v3)
		panic(_rad995b200Return)
	}
}
