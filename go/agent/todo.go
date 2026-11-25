package agent

import (
	"context"
	"fmt"
	"strings"
)

func (f Files) Todo(_ context.Context, items []TodoItem) (result1 Result) {
	__ractx := &_ra5a684406Ctx{v0: f, v1: items}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra5a684406RecoverReturn(value)
	}()
	defer func() {
		_ra5a684406RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5a684406Ctx struct {
	v0     Files
	v1     []TodoItem
	t2     Result
	v3     []TodoItem
	v4     int
	v5     TodoItem
	v6     string
	v7     bool
	defers []func()
	t9     []TodoItem
}

func (__ractx *_ra5a684406Ctx) _ra5a684406Cond2() bool {
	return len(__ractx.v1) > maxTodoItems
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Then3() {
	{
		__ractx.t2 = Result{Output: fmt.Sprintf("todo: at most %d items", maxTodoItems), ExitCode: 1}
		panic(_ra5a684406Return)
	}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406If1() {
	if __ractx._ra5a684406Cond2() {
		__ractx._ra5a684406Then3()
	}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Step4() {
	__ractx.v3 = make([]TodoItem, len(__ractx.v1))
}
func (__ractx *_ra5a684406Ctx) _ra5a684406RangeValue6() {
	__ractx.t9 = __ractx.v1
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Cond9() bool {
	return strings.TrimSpace(__ractx.v5.Content) == ""
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Then10() {
	{
		__ractx.t2 = Result{Output: "todo: content must not be empty", ExitCode: 1}
		panic(_ra5a684406Return)
	}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406If8() {
	if __ractx._ra5a684406Cond9() {
		__ractx._ra5a684406Then10()
	}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Step11() {
	__ractx.v6, __ractx.v7 = normalizeStatus(__ractx.v5.Status)
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Cond13() bool {
	return !__ractx.v7
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Then14() {
	{
		__ractx.t2 = Result{Output: "todo: status must be pending / in_progress / done", ExitCode: 1}
		panic(_ra5a684406Return)
	}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406If12() {
	if __ractx._ra5a684406Cond13() {
		__ractx._ra5a684406Then14()
	}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Step15() {
	__ractx.v3[__ractx.v4] = TodoItem{Content: __ractx.v5.Content, Status: __ractx.v6}
}
func (__ractx *_ra5a684406Ctx) _ra5a684406Loop7() {
	__ractx._ra5a684406If8()
	__ractx._ra5a684406Step11()
	__ractx._ra5a684406If12()
	__ractx._ra5a684406Step15()
}
