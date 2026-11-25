package cases

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

func Run(ctx context.Context, dir string, out io.Writer) (result1 Report, result2 error) {
	__ractx := &_ra3f451250Ctx{v0: ctx, v1: dir, v2: out}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra3f451250RecoverReturn(value)
	}()
	defer func() {
		_ra3f451250RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3f451250Ctx struct {
	v0     context.Context
	v1     string
	v2     io.Writer
	t3     Report
	t4     error
	v5     Plan
	v6     error
	v7     time.Time
	v8     Report
	v9     func(runErr error) (Report, error)
	v10    string
	v11    error
	v12    context.Context
	v13    context.CancelFunc
	v14    Variant
	v15    string
	v16    error
	defers []func()
}

func (__ractx *_ra3f451250Ctx) _ra3f451250Step1() {
	__ractx.v5, __ractx.v6 = Load(__ractx.v1)
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then4() {
	{
		__ractx.t3, __ractx.t4 = Report{}, __ractx.v6
		panic(_ra3f451250Return)
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250If2() {
	if __ractx._ra3f451250Cond3() {
		__ractx._ra3f451250Then4()
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step5() {
	__ractx.v7 = time.Now()
	__ractx.v8 = Report{ID: __ractx.v5.ID, Lang: __ractx.v5.Lang, Title: __ractx.v5.Title, Status: "failed"}
	__ractx.v9 = func(runErr error) (Report, error) {
		__ractx.v8.Elapsed = time.Since(__ractx.v7)
		return __ractx.v8, runErr
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step6() {
	__ractx.v10, __ractx.v6 = os.MkdirTemp("", "reassay-case-")
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond8() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then9() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v9(fmt.Errorf("%s: create workspace: %w", __ractx.v5.ID, __ractx.v6))
		panic(_ra3f451250Return)
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250If7() {
	if __ractx._ra3f451250Cond8() {
		__ractx._ra3f451250Then9()
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond11() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra3f451250Ctx) _ra3f451250IfInit12() {
	__ractx.v11 = copyTree(__ractx.v1, __ractx.v10)
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then13() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v9(fmt.Errorf("%s: copy fixture: %w", __ractx.v5.ID, __ractx.v11))
		panic(_ra3f451250Return)
	}
}
