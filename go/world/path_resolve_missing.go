package world

import (
	"fmt"
	"io/fs"
)

func (w *World) resolveMissing(current, next, part string,
	last, createParents bool, missing error) (result1 string, result2 bool, result3 error) {
	__ractx := &_ra3866b402Ctx{v0: w, v1: current, v2: next, v3: part, v4: last, v5: createParents, v6: missing}
	defer func() {
		value := recover()
		result1 = __ractx.t7
		result2 = __ractx.t8
		result3 = __ractx.t9
		_ra3866b402RecoverReturn(value)
	}()
	defer func() {
		_ra3866b402RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3866b402Ctx struct {
	v0     *World
	v1     string
	v2     string
	v3     string
	v4     bool
	v5     bool
	v6     error
	t7     string
	t8     bool
	t9     error
	v10    *cachedNames
	v11    error
	v12    bool
	v13    string
	v14    error
	defers []func()
}

func (__ractx *_ra3866b402Ctx) _ra3866b402Step1() {
	__ractx.v10, __ractx.v11 = __ractx.v0.directoryNames(__ractx.v1)
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Cond3() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Then4() {
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = "", false, __ractx.v11
		panic(_ra3866b402Return)
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402If2() {
	if __ractx._ra3866b402Cond3() {
		__ractx._ra3866b402Then4()
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Step5() {
	__ractx.v12, __ractx.v13 = __ractx.v10.lookup(__ractx.v3)
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Cond7() bool {
	return __ractx.v12
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Then8() {
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = "", false,
			fmt.Errorf("%w: %s appeared while resolving", fs.ErrNotExist, __ractx.v3)
		panic(_ra3866b402Return)
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402If6() {
	if __ractx._ra3866b402Cond7() {
		__ractx._ra3866b402Then8()
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Cond10() bool {
	return __ractx.v13 != ""
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Then11() {
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = "", false, caseCollision(__ractx.v3, __ractx.v13)
		panic(_ra3866b402Return)
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402If9() {
	if __ractx._ra3866b402Cond10() {
		__ractx._ra3866b402Then11()
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Cond13() bool {
	return __ractx.v4
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Then14() {
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v2, true, nil
		panic(_ra3866b402Return)
	}
}
