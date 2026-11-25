package executor

import (
	"fmt"
	"path/filepath"
	"reassay/bash"
)

func resolveMount(owner, project, root string) (result1 bash.Mount, result2 error) {
	__ractx := &_raddd55fb6Ctx{v0: owner, v1: project, v2: root}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_raddd55fb6RecoverReturn(value)
	}()
	defer func() {
		_raddd55fb6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raddd55fb6Ctx struct {
	v0     string
	v1     string
	v2     string
	t3     bash.Mount
	t4     error
	v5     string
	v6     error
	defers []func()
}

func (__ractx *_raddd55fb6Ctx) _raddd55fb6Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Step4() {
	__ractx.v0 = defaultOwner()
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Then3() {
	__ractx._raddd55fb6Step4()
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6If1() {
	if __ractx._raddd55fb6Cond2() {
		__ractx._raddd55fb6Then3()
	}
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Cond6() bool {
	return __ractx.v1 == ""
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Step8() {
	__ractx.v5, __ractx.v6 = filepath.Abs(__ractx.v2)
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Step12() {
	__ractx.v5 = filepath.Clean(__ractx.v2)
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Then11() {
	__ractx._raddd55fb6Step12()
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6If9() {
	if __ractx._raddd55fb6Cond10() {
		__ractx._raddd55fb6Then11()
	}
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Step13() {
	__ractx.v1 = filepath.Base(__ractx.v5)
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Then7() {
	__ractx._raddd55fb6Step8()
	__ractx._raddd55fb6If9()
	__ractx._raddd55fb6Step13()
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6If5() {
	if __ractx._raddd55fb6Cond6() {
		__ractx._raddd55fb6Then7()
	}
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Cond15() bool {
	return !validMountName(__ractx.v0)
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Then16() {
	{
		__ractx.t3, __ractx.t4 = bash.Mount{},
			fmt.Errorf("-owner %q is invalid: only letters, digits, - and _ are allo"+
				"wed; it must not be empty, . or ..", __ractx.v0)
		panic(_raddd55fb6Return)
	}
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6If14() {
	if __ractx._raddd55fb6Cond15() {
		__ractx._raddd55fb6Then16()
	}
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6Cond18() bool {
	return !validMountName(__ractx.v1)
}
