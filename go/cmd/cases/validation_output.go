package main

import (
	"fmt"
	"io"
	"reassay/cases"
)

func listPlans(plans []cases.Plan, stdout io.Writer) int {
	for _, plan := range plans {
		fmt.Fprintf(stdout, "%-24s %-7s %s\n", plan.ID, plan.Lang, plan.Title)
	}
	return 0
}
func reportValidation(plans []cases.Plan, asJSON, explicit bool, stdout io.Writer) (result1 int) {
	__ractx := &_ra5f47ca34Ctx{v0: plans, v1: asJSON, v2: explicit, v3: stdout}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra5f47ca34RecoverReturn(value)
	}()
	defer func() {
		_ra5f47ca34RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5f47ca34Ctx struct {
	v0     []cases.Plan
	v1     bool
	v2     bool
	v3     io.Writer
	t4     int
	v5     []outcome
	v6     cases.Plan
	v7     outcome
	defers []func()
	t9     []cases.Plan
	t10    []outcome
}

func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Step1() {
	__ractx.v5 = make([]outcome, 0, len(__ractx.v0))
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34RangeValue3() {
	__ractx.t9 = __ractx.v0
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Step5() {
	__ractx.v5 = append(__ractx.v5, validatedOutcome(__ractx.v6))
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Loop4() {
	__ractx._ra5f47ca34Step5()
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Range2() {
	__ractx._ra5f47ca34RangeValue3()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra5f47ca34RunLoop(1, func() {
			__ractx._ra5f47ca34Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Cond7() bool {
	return __ractx.v1
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Then8() {
	{
		__ractx.t4 = encodeResults(__ractx.v5, __ractx.v3)
		panic(_ra5f47ca34Return)
	}
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34If6() {
	if __ractx._ra5f47ca34Cond7() {
		__ractx._ra5f47ca34Then8()
	}
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34RangeValue10() {
	__ractx.t10 = __ractx.v5
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Step12() {
	fmt.Fprintf(__ractx.v3, "valid   %-24s %-7s %s\n", __ractx.v7.ID, __ractx.v7.Lang, __ractx.v7.Title)
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Loop11() {
	__ractx._ra5f47ca34Step12()
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Range9() {
	__ractx._ra5f47ca34RangeValue10()
	for _, __ractx.v7 = range __ractx.t10 {
		if _ra5f47ca34RunLoop(2, func() {
			__ractx._ra5f47ca34Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f47ca34Ctx) _ra5f47ca34Step13() {
	fmt.Fprintf(__ractx.v3, "\n%d fixtures validated\n", len(__ractx.v5))
}
