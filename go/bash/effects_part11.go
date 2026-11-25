package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Range7() {
	__ractx._ra5b7aabf4RangeValue8()
	for _, __ractx.v7 = range __ractx.t13 {
		if _ra5b7aabf4RunLoop(2, func() {
			__ractx._ra5b7aabf4Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step11() {
	__ractx.v8 = ""
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Cond13() bool {
	return len(__ractx.v5) == 0
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step15() {
	__ractx.v5 = []string{"this run only deleted resources; the deleted bytes have no l" +
		"ocal backup, so they must be re-pulled, re-built, or restore" + "d from a backup"}
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step16() {
	__ractx.v8 = "deletion is not compensable: the image/container bytes are n" + "o longer in the daemon"
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Then14() {
	__ractx._ra5b7aabf4Step15()
	__ractx._ra5b7aabf4Step16()
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4If12() {
	if __ractx._ra5b7aabf4Cond13() {
		__ractx._ra5b7aabf4Then14()
	}
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step17() {
	__ractx.v9 = append(append([]string(nil), __ractx.v4...), __ractx.v3...)
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step18() {
	__ractx.v10 = strings.Join(__ractx.v9, ",")
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Cond20() bool {
	return __ractx.v10 == ""
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step22() {
	__ractx.v10 = "docker daemon resource change"
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Then21() {
	__ractx._ra5b7aabf4Step22()
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4If19() {
	if __ractx._ra5b7aabf4Cond20() {
		__ractx._ra5b7aabf4Then21()
	}
}
func (__ractx *_ra5b7aabf4Ctx) execute() {
	__ractx._ra5b7aabf4Step1()
	__ractx._ra5b7aabf4Step2()
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._ra5b7aabf4Range3()
	__ractx._ra5b7aabf4Range7()
	__ractx._ra5b7aabf4Step11()
	__ractx._ra5b7aabf4If12()
	__ractx._ra5b7aabf4Step17()
	__ractx._ra5b7aabf4Step18()
	__ractx._ra5b7aabf4If19()
	{
		__ractx.t2 = world.Effect{Tier: 1, Resource: "docker",
			Identity: __ractx.v10, Before: summarizeDocker(__ractx.v0),
			After: summarizeDocker(__ractx.v1), Compensation: strings.Join(__ractx.v5, " && "), Why: __ractx.v8}
		panic(_ra5b7aabf4Return)
	}
}

var _ra5b7aabf4Return = &struct{}{}

type _ra5b7aabf4Loop struct {
	id        int
	breakLoop bool
}

func _ra5b7aabf4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5b7aabf4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5b7aabf4Return {
		panic(value)
	}
}
