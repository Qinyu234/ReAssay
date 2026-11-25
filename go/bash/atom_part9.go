package bash

import (
	"reassay/world"
	"strings"
)

func changeDir(w *world.World, mount Mount, path, cwd string) (result1 string, result2 error) {
	__ractx := &_ra8700a831Ctx{v0: w, v1: mount, v2: path, v3: cwd}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra8700a831RecoverReturn(value)
	}()
	defer func() {
		_ra8700a831RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8700a831Ctx struct {
	v0     *world.World
	v1     Mount
	v2     string
	v3     string
	t4     string
	t5     error
	v6     string
	v7     string
	v8     string
	v9     Layer
	v10    string
	v11    bool
	v12    bool
	v13    error
	defers []func()
	t15    []string
	t16    string
}

func (__ractx *_ra8700a831Ctx) _ra8700a831Cond2() bool {
	return __ractx.v2 == ""
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Then3() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v1.Start(), nil
		panic(_ra8700a831Return)
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831If1() {
	if __ractx._ra8700a831Cond2() {
		__ractx._ra8700a831Then3()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step4() {
	__ractx.v6 = __ractx.v3
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Cond6() bool {
	return strings.HasPrefix(__ractx.v2, "/")
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step8() {
	__ractx.v6 = "/"
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Then7() {
	__ractx._ra8700a831Step8()
}
func (__ractx *_ra8700a831Ctx) _ra8700a831If5() {
	if __ractx._ra8700a831Cond6() {
		__ractx._ra8700a831Then7()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831RangeValue10() {
	__ractx.t15 = strings.Split(__ractx.v2, "/")
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Case13() bool {
	return _ra8700a831Any(func() bool {
		return __ractx.t16 == ""
	}, func() bool {
		return __ractx.t16 == "."
	})
}
func (__ractx *_ra8700a831Ctx) _ra8700a831CaseBody14() {
	panic(_ra8700a831Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Case15() bool {
	return __ractx.t16 == ".."
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Step17() {
	__ractx.v6 = parentOf(__ractx.v6)
}
func (__ractx *_ra8700a831Ctx) _ra8700a831CaseBody16() {
	__ractx._ra8700a831Step17()
}
