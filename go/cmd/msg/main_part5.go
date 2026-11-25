package main

import (
	"fmt"
	"os"
	"reassay/filesystem"
	"reassay/hlc"
)

func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Step12() {
	__ractx.v8, __ractx.v6 = resolveMount(__ractx.v0.owner, __ractx.v0.project, __ractx.v1)
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Cond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Then15() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, __ractx.v6
		panic(_ra3c49b9b6Return)
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6If13() {
	if __ractx._ra3c49b9b6Cond14() {
		__ractx._ra3c49b9b6Then15()
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Step16() {
	__ractx.v9, __ractx.v6 = filesystem.New(__ractx.v5, __ractx.v7, __ractx.v8)
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Then19() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, fmt.Errorf("cannot start FS manager: %w", __ractx.v6)
		panic(_ra3c49b9b6Return)
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6If17() {
	if __ractx._ra3c49b9b6Cond18() {
		__ractx._ra3c49b9b6Then19()
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Step20() {
	__ractx.v10, __ractx.v6 = hlc.Open(__ractx.v5.State())
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Cond22() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Then23() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, fmt.Errorf("cannot open logical clock: %w", __ractx.v6)
		panic(_ra3c49b9b6Return)
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6If21() {
	if __ractx._ra3c49b9b6Cond22() {
		__ractx._ra3c49b9b6Then23()
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Step24() {
	__ractx.v9.Clock = __ractx.v10
	fmt.Fprintf(os.Stderr, "namespace %s\n", __ractx.v8.Path())
}
func (__ractx *_ra3c49b9b6Ctx) execute() {
	__ractx._ra3c49b9b6If1()
	__ractx._ra3c49b9b6Step4()
	__ractx._ra3c49b9b6If5()
	__ractx._ra3c49b9b6Step8()
	__ractx._ra3c49b9b6If9()
	__ractx._ra3c49b9b6Step12()
	__ractx._ra3c49b9b6If13()
	__ractx._ra3c49b9b6Step16()
	__ractx._ra3c49b9b6If17()
	__ractx._ra3c49b9b6Step20()
	__ractx._ra3c49b9b6If21()
	__ractx._ra3c49b9b6Step24()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v9, __ractx.v7, nil
		panic(_ra3c49b9b6Return)
	}
}

var _ra3c49b9b6Return = &struct{}{}

type _ra3c49b9b6Loop struct {
	id        int
	breakLoop bool
}

func _ra3c49b9b6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
