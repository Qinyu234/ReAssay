package main

import (
	"fmt"
	"reassay/cases"
)

func (__ractx *_ra542f49f1Ctx) _ra542f49f1If11() {
	if __ractx._ra542f49f1Cond12() {
		__ractx._ra542f49f1Then13()
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Step15() {
	__ractx.v11, __ractx.v12 = loadAndValidate(*__ractx.v5, *__ractx.v6)
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Cond17() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Step19() {
	fmt.Fprintf(__ractx.v2, "cases: %v\n", __ractx.v12)
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Then18() {
	__ractx._ra542f49f1Step19()
	{
		__ractx.t3 = 2
		panic(_ra542f49f1Return)
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1If16() {
	if __ractx._ra542f49f1Cond17() {
		__ractx._ra542f49f1Then18()
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Cond21() bool {
	return *__ractx.v9
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Then22() {
	{
		__ractx.t3 = listPlans(__ractx.v11, __ractx.v1)
		panic(_ra542f49f1Return)
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1If20() {
	if __ractx._ra542f49f1Cond21() {
		__ractx._ra542f49f1Then22()
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Cond24() bool {
	return *__ractx.v8 || !cases.Enabled()
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1Then25() {
	{
		__ractx.t3 = reportValidation(__ractx.v11, *__ractx.v7, *__ractx.v8, __ractx.v1)
		panic(_ra542f49f1Return)
	}
}
func (__ractx *_ra542f49f1Ctx) _ra542f49f1If23() {
	if __ractx._ra542f49f1Cond24() {
		__ractx._ra542f49f1Then25()
	}
}
func (__ractx *_ra542f49f1Ctx) execute() {
	__ractx._ra542f49f1Step1()
	__ractx._ra542f49f1Step2()
	__ractx._ra542f49f1Step3()
	__ractx._ra542f49f1If4()
	__ractx._ra542f49f1If11()
	__ractx._ra542f49f1Step15()
	__ractx._ra542f49f1If16()
	__ractx._ra542f49f1If20()
	__ractx._ra542f49f1If23()
	{
		__ractx.t3 = runPlans(*__ractx.v5, __ractx.v11, *__ractx.v7, __ractx.v1)
		panic(_ra542f49f1Return)
	}
}

var _ra542f49f1Return = &struct{}{}

type _ra542f49f1Loop struct {
	id        int
	breakLoop bool
}

func _ra542f49f1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra542f49f1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra542f49f1Return {
		panic(value)
	}
}
