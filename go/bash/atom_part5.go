package bash

import "reassay/world"

func _rad995b200All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad995b200Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func leaveScope(atom Atom, cwd string) (result1 string,
	result2 int, result3 []world.Pair, result4 string, result5 error) {
	__ractx := &_raf18aea27Ctx{v0: atom, v1: cwd}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		result4 = __ractx.t5
		result5 = __ractx.t6
		_raf18aea27RecoverReturn(value)
	}()
	defer func() {
		_raf18aea27RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf18aea27Ctx struct {
	v0     Atom
	v1     string
	t2     string
	t3     int
	t4     []world.Pair
	t5     string
	t6     error
	v7     *scope
	v8     int
	v9     error
	v10    string
	v11    bool
	defers []func()
}

func (__ractx *_raf18aea27Ctx) _raf18aea27Step1() {
	__ractx.v7 = __ractx.v0.leave
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step2() {
	__ractx.v8, __ractx.v9 = 0, error(nil)
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step3() {
	__ractx.v10 = __ractx.v1
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Cond5() bool {
	return __ractx.v7.entered
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step7() {
	__ractx.v8, __ractx.v9 = __ractx.v7.lastExit, __ractx.v7.lastErr
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Cond9() bool {
	return __ractx.v7.negate
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step11() {
	__ractx.v11 = __ractx.v9 == nil && __ractx.v8 == 0
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Cond13() bool {
	return __ractx.v11
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step15() {
	__ractx.v8, __ractx.v9 = 1, nil
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Then14() {
	__ractx._raf18aea27Step15()
}
func (__ractx *_raf18aea27Ctx) _raf18aea27If12() {
	if __ractx._raf18aea27Cond13() {
		__ractx._raf18aea27Then14()
		return
	} else {
		__ractx._raf18aea27Else16()
	}
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Step17() {
	__ractx.v8, __ractx.v9 = 0, nil
}
func (__ractx *_raf18aea27Ctx) _raf18aea27Else16() {
	__ractx._raf18aea27Step17()
}
