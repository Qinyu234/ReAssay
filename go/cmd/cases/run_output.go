package main

import (
	"fmt"
	"io"
	"strings"
)

func printRuns(results []outcome, stdout io.Writer) {
	__ractx := &_ra55a0a9dCtx{v0: results, v1: stdout}
	defer func() {
		value := recover()
		_ra55a0a9dRecoverReturn(value)
	}()
	defer func() {
		_ra55a0a9dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra55a0a9dCtx struct {
	v0     []outcome
	v1     io.Writer
	v2     int
	v3     int
	v4     outcome
	defers []func()
	t6     []outcome
}

func (__ractx *_ra55a0a9dCtx) _ra55a0a9dStep1() {
	__ractx.v2, __ractx.v3 = 0, 0
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dRangeValue3() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dStep5() {
	fmt.Fprintf(__ractx.v1, "%-8s %-24s %-7s %6d ms  %s\n",
		__ractx.v4.Status, __ractx.v4.ID, __ractx.v4.Lang, __ractx.v4.Elapsed, __ractx.v4.Title)
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dCond7() bool {
	return __ractx.v4.Error != "" && __ractx.v4.Status != "skipped"
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dStep9() {
	fmt.Fprintf(__ractx.v1, "         %s\n", strings.ReplaceAll(__ractx.v4.Error, "\n", "\n         "))
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dThen8() {
	__ractx._ra55a0a9dStep9()
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dIf6() {
	if __ractx._ra55a0a9dCond7() {
		__ractx._ra55a0a9dThen8()
	}
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dStep10() {
	__ractx.v2 += boolCount(__ractx.v4.Status == "failed")
	__ractx.v3 += boolCount(__ractx.v4.Status == "skipped")
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dLoop4() {
	__ractx._ra55a0a9dStep5()
	__ractx._ra55a0a9dIf6()
	__ractx._ra55a0a9dStep10()
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dRange2() {
	__ractx._ra55a0a9dRangeValue3()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra55a0a9dRunLoop(1, func() {
			__ractx._ra55a0a9dLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra55a0a9dCtx) _ra55a0a9dStep11() {
	fmt.Fprintf(__ractx.v1, "\n%d fixtures, %d passed, %d failed, %d skipped\n",
		len(__ractx.v0), len(__ractx.v0)-__ractx.v2-__ractx.v3, __ractx.v2, __ractx.v3)
}
func (__ractx *_ra55a0a9dCtx) execute() {
	__ractx._ra55a0a9dStep1()
	__ractx._ra55a0a9dRange2()
	__ractx._ra55a0a9dStep11()
}

var _ra55a0a9dReturn = &struct{}{}

type _ra55a0a9dLoop struct {
	id        int
	breakLoop bool
}

func _ra55a0a9dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra55a0a9dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra55a0a9dReturn {
		panic(value)
	}
}
