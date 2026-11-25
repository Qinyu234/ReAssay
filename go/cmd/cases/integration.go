package main

import (
	"context"
	"io"
	"path/filepath"
	"reassay/cases"
	"time"
)

func runPlans(root string, plans []cases.Plan, asJSON bool, stdout io.Writer) (result1 int) {
	__ractx := &_ra5139acb6Ctx{v0: root, v1: plans, v2: asJSON, v3: stdout}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra5139acb6RecoverReturn(value)
	}()
	defer func() {
		_ra5139acb6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5139acb6Ctx struct {
	v0     string
	v1     []cases.Plan
	v2     bool
	v3     io.Writer
	t4     int
	v5     []outcome
	v6     int
	v7     int
	v8     cases.Plan
	v9     time.Time
	v10    io.Writer
	v11    cases.Report
	v12    error
	v13    outcome
	defers []func()
	t15    []cases.Plan
}

func (__ractx *_ra5139acb6Ctx) _ra5139acb6Step1() {
	__ractx.v5 = make([]outcome, 0, len(__ractx.v1))
	__ractx.v6 = 0
	__ractx.v7 = 0
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6RangeValue3() {
	__ractx.t15 = __ractx.v1
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Step5() {
	__ractx.v9 = time.Now()
	__ractx.v10 = __ractx.v3
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Cond7() bool {
	return __ractx.v2
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Step9() {
	__ractx.v10 = io.Discard
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Then8() {
	__ractx._ra5139acb6Step9()
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6If6() {
	if __ractx._ra5139acb6Cond7() {
		__ractx._ra5139acb6Then8()
	}
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Step10() {
	__ractx.v11, __ractx.v12 = cases.Run(context.Background(), filepath.Join(__ractx.v0, __ractx.v8.ID), __ractx.v10)
	__ractx.v13 = outcome{ID: __ractx.v8.ID, Lang: __ractx.v8.Lang,
		Title: __ractx.v8.Title, Status: __ractx.v11.Status,
		Variant: __ractx.v11.Variant, Commands: __ractx.v11.Commands, Elapsed: elapsedSince(__ractx.v9)}
	__ractx.v13.Status, __ractx.v13.Error = classifyRun(__ractx.v11.Status, __ractx.v12)
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Cond12() bool {
	return __ractx.v13.Status == "failed"
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Step14() {
	__ractx.v6++
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Then13() {
	__ractx._ra5139acb6Step14()
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6If11() {
	if __ractx._ra5139acb6Cond12() {
		__ractx._ra5139acb6Then13()
	}
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Cond16() bool {
	return __ractx.v13.Status == "skipped"
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Step18() {
	__ractx.v7++
}
func (__ractx *_ra5139acb6Ctx) _ra5139acb6Then17() {
	__ractx._ra5139acb6Step18()
}
