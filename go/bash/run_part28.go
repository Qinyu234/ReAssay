package bash

import (
	"reassay/world"
	"strings"
)

func _rad5693f9LoopMatches(signal _rad5693f9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad5693f9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad5693f9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func findStep(w *world.World, dir, glob string) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_raee23e28fCtx{v0: w, v1: dir, v2: glob}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_raee23e28fRecoverReturn(value)
	}()
	defer func() {
		_raee23e28fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raee23e28fCtx struct {
	v0     *world.World
	v1     string
	v2     string
	t3     string
	t4     []world.Pair
	t5     error
	v6     []string
	v7     error
	v8     string
	v9     string
	v10    []string
	v11    string
	v12    string
	v13    string
	defers []func()
	t15    []string
}

func (__ractx *_raee23e28fCtx) _raee23e28fStep1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.List()
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen4() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = "", nil, __ractx.v7
		panic(_raee23e28fReturn)
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf2() {
	if __ractx._raee23e28fCond3() {
		__ractx._raee23e28fThen4()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep5() {
	__ractx.v8 = strings.TrimSuffix(__ractx.v1, "/")
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond7() bool {
	return __ractx.v8 == "."
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep9() {
	__ractx.v8 = ""
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen8() {
	__ractx._raee23e28fStep9()
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf6() {
	if __ractx._raee23e28fCond7() {
		__ractx._raee23e28fThen8()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep10() {
	__ractx.v9 = __ractx.v8
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond12() bool {
	return __ractx.v9 != ""
}
