package bash

import "reassay/world"

func _ra6bcaccbaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6bcaccbaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type readPaths struct {
	world *world.World
	mount Mount
	cwd   string
	seen  map[string]bool
}

func (r *readPaths) step(s *step) {
	__ractx := &_raa56a4751Ctx{v0: r, v1: s}
	defer func() {
		value := recover()
		_raa56a4751RecoverReturn(value)
	}()
	defer func() {
		_raa56a4751RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa56a4751Ctx struct {
	v0     *readPaths
	v1     *step
	v2     string
	defers []func()
	t4     stepKind
	t5     []string
}

func (__ractx *_raa56a4751Ctx) _raa56a4751Case2() bool {
	return __ractx.t4 == stepCat
}
func (__ractx *_raa56a4751Ctx) _raa56a4751RangeValue5() {
	__ractx.t5 = __ractx.v1.paths
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step7() {
	__ractx.v0.file(__ractx.v2)
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Loop6() {
	__ractx._raa56a4751Step7()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Range4() {
	__ractx._raa56a4751RangeValue5()
	for _, __ractx.v2 = range __ractx.t5 {
		if _raa56a4751RunLoop(1, func() {
			__ractx._raa56a4751Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody3() {
	__ractx._raa56a4751Range4()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case8() bool {
	return _raa56a4751Any(func() bool {
		return __ractx.t4 == stepLs
	}, func() bool {
		return __ractx.t4 == stepFind
	})
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step10() {
	__ractx.v0.dir(__ractx.v1.path)
}
func (__ractx *_raa56a4751Ctx) _raa56a4751CaseBody9() {
	__ractx._raa56a4751Step10()
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Case11() bool {
	return __ractx.t4 == stepGrep
}
func (__ractx *_raa56a4751Ctx) _raa56a4751Step13() {
	__ractx.v0.glob(__ractx.v1.glob)
}
