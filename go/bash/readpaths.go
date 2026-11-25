package bash

import "reassay/world"

func ReadPaths(w *world.World, atom Atom, cwd string) (result1 []string) {
	__ractx := &_rac005f248Ctx{v0: w, v1: atom, v2: cwd}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_rac005f248RecoverReturn(value)
	}()
	defer func() {
		_rac005f248RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac005f248Ctx struct {
	v0     *world.World
	v1     Atom
	v2     string
	t3     []string
	v4     Mount
	v5     bool
	v6     *readPaths
	v7     []string
	v8     string
	defers []func()
	t10    map[string]bool
}

func (__ractx *_rac005f248Ctx) _rac005f248Cond2() bool {
	return __ractx.v0 == nil || __ractx.v1.Step == nil
}
func (__ractx *_rac005f248Ctx) _rac005f248Then3() {
	{
		__ractx.t3 = nil
		panic(_rac005f248Return)
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248If1() {
	if __ractx._rac005f248Cond2() {
		__ractx._rac005f248Then3()
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248Step4() {
	__ractx.v4, __ractx.v5 = mountAt(__ractx.v2)
}
func (__ractx *_rac005f248Ctx) _rac005f248Cond6() bool {
	return !__ractx.v5
}
func (__ractx *_rac005f248Ctx) _rac005f248Then7() {
	{
		__ractx.t3 = nil
		panic(_rac005f248Return)
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248If5() {
	if __ractx._rac005f248Cond6() {
		__ractx._rac005f248Then7()
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248Step8() {
	__ractx.v6 = &readPaths{world: __ractx.v0, mount: __ractx.v4, cwd: __ractx.v2, seen: make(map[string]bool)}
	__ractx.v6.step(__ractx.v1.Step)
}
func (__ractx *_rac005f248Ctx) _rac005f248Cond10() bool {
	return len(__ractx.v6.seen) == 0
}
func (__ractx *_rac005f248Ctx) _rac005f248Then11() {
	{
		__ractx.t3 = nil
		panic(_rac005f248Return)
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248If9() {
	if __ractx._rac005f248Cond10() {
		__ractx._rac005f248Then11()
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248Step12() {
	__ractx.v7 = make([]string, 0, len(__ractx.v6.seen))
}
func (__ractx *_rac005f248Ctx) _rac005f248RangeValue14() {
	__ractx.t10 = __ractx.v6.seen
}
func (__ractx *_rac005f248Ctx) _rac005f248Step16() {
	__ractx.v7 = append(__ractx.v7, __ractx.v8)
}
func (__ractx *_rac005f248Ctx) _rac005f248Loop15() {
	__ractx._rac005f248Step16()
}
