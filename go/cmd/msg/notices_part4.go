package main

import (
	"fmt"
	"path/filepath"
	"reassay/bash"
)

type _ra72899cf3Ctx struct {
	v0     string
	v1     string
	v2     string
	t3     bash.Mount
	t4     error
	defers []func()
}

func (__ractx *_ra72899cf3Ctx) _ra72899cf3Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Step4() {
	__ractx.v0 = defaultOwner()
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Then3() {
	__ractx._ra72899cf3Step4()
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3If1() {
	if __ractx._ra72899cf3Cond2() {
		__ractx._ra72899cf3Then3()
	}
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Cond6() bool {
	return __ractx.v1 == ""
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Step8() {
	__ractx.v1 = filepath.Base(filepath.Clean(__ractx.v2))
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Then7() {
	__ractx._ra72899cf3Step8()
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3If5() {
	if __ractx._ra72899cf3Cond6() {
		__ractx._ra72899cf3Then7()
	}
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Cond10() bool {
	return !validMountName(__ractx.v0)
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Then11() {
	{
		__ractx.t3, __ractx.t4 = bash.Mount{},
			fmt.Errorf("invalid -owner %q: only letters, digits, - and _ are allowed"+
				"; it cannot be empty, \".\" or \"..\"", __ractx.v0)
		panic(_ra72899cf3Return)
	}
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3If9() {
	if __ractx._ra72899cf3Cond10() {
		__ractx._ra72899cf3Then11()
	}
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Cond13() bool {
	return !validMountName(__ractx.v1)
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3Then14() {
	{
		__ractx.t3, __ractx.t4 = bash.Mount{},
			fmt.Errorf("invalid -project %q: only letters, digits, - and _ are allow"+
				"ed; it cannot be empty, \".\" or \"..\"", __ractx.v1)
		panic(_ra72899cf3Return)
	}
}
func (__ractx *_ra72899cf3Ctx) _ra72899cf3If12() {
	if __ractx._ra72899cf3Cond13() {
		__ractx._ra72899cf3Then14()
	}
}
func (__ractx *_ra72899cf3Ctx) execute() {
	__ractx._ra72899cf3If1()
	__ractx._ra72899cf3If5()
	__ractx._ra72899cf3If9()
	__ractx._ra72899cf3If12()
	{
		__ractx.t3, __ractx.t4 = bash.Mount{Owner: __ractx.v0, Project: __ractx.v1}, nil
		panic(_ra72899cf3Return)
	}
}

var _ra72899cf3Return = &struct{}{}

type _ra72899cf3Loop struct {
	id        int
	breakLoop bool
}

func _ra72899cf3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
