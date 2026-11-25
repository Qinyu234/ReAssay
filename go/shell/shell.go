package shell

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

var launch = func(ctx context.Context, name string, args []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}
var (
	browserCandidates = platformBrowsers
	fallbackOpener    = platformOpener
)

type candidate struct {
	name  string
	label string
}

func Open(ctx context.Context, url string) (how string, err error) {
	__ractx := &_raa7c01d5aCtx{v0: ctx, v1: url}
	defer func() {
		value := recover()
		how = __ractx.v2
		err = __ractx.v3
		_raa7c01d5aRecoverReturn(value)
	}()
	defer func() {
		_raa7c01d5aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa7c01d5aCtx struct {
	v0     context.Context
	v1     string
	v2     string
	v3     error
	v4     string
	v5     []string
	v6     error
	v7     error
	v8     []string
	v9     candidate
	v10    []string
	v11    error
	v12    error
	v13    string
	v14    string
	v15    []string
	v16    bool
	v17    error
	v18    string
	defers []func()
	t20    []candidate
}

func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond2() bool {
	return strings.TrimSpace(__ractx.v1) == ""
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen3() {
	{
		__ractx.v2, __ractx.v3 = "", errors.New("shell: URL is empty")
		panic(_raa7c01d5aReturn)
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf1() {
	if __ractx._raa7c01d5aCond2() {
		__ractx._raa7c01d5aThen3()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond5() bool {
	return __ractx.v4 != ""
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIfInit6() {
	__ractx.v4 = strings.TrimSpace(os.Getenv("REASSAY_BROWSER"))
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep8() {
	__ractx.v4 = resolveCommand(__ractx.v4)
	__ractx.v2 = "REASSAY_BROWSER=" + __ractx.v4
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep9() {
	__ractx.v5, __ractx.v6 = appArgs(__ractx.v1)
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen12() {
	{
		__ractx.v2, __ractx.v3 = __ractx.v2, __ractx.v6
		panic(_raa7c01d5aReturn)
	}
}
