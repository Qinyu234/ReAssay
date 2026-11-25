package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reassay/modelserver"
	"strings"
)

func readModelToken(explicit string) (result1 string, result2 error) {
	__ractx := &_ra83dc464dCtx{v0: explicit}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra83dc464dRecoverReturn(value)
	}()
	defer func() {
		_ra83dc464dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra83dc464dCtx struct {
	v0     string
	t1     string
	t2     error
	v3     []byte
	v4     error
	v5     string
	v6     string
	v7     []byte
	v8     error
	defers []func()
}

func (__ractx *_ra83dc464dCtx) _ra83dc464dCond2() bool {
	return __ractx.v0 != ""
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dStep4() {
	__ractx.v3, __ractx.v4 = os.ReadFile(__ractx.v0)
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dThen7() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("reading -model-token-file %s: %w", __ractx.v0, __ractx.v4)
		panic(_ra83dc464dReturn)
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dIf5() {
	if __ractx._ra83dc464dCond6() {
		__ractx._ra83dc464dThen7()
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dThen3() {
	__ractx._ra83dc464dStep4()
	__ractx._ra83dc464dIf5()
	{
		__ractx.t1, __ractx.t2 = strings.TrimSpace(string(__ractx.v3)), nil
		panic(_ra83dc464dReturn)
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dIf1() {
	if __ractx._ra83dc464dCond2() {
		__ractx._ra83dc464dThen3()
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dCond9() bool {
	return __ractx.v5 != ""
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dIfInit10() {
	__ractx.v5 = strings.TrimSpace(os.Getenv("REASSAY_MODEL_TOKEN"))
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dThen11() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra83dc464dReturn)
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dIf8() {
	__ractx._ra83dc464dIfInit10()
	if __ractx._ra83dc464dCond9() {
		__ractx._ra83dc464dThen11()
	}
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dStep12() {
	__ractx.v6 = filepath.Join(modelserver.DefaultRoot(), "token")
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dStep13() {
	__ractx.v7, __ractx.v8 = os.ReadFile(__ractx.v6)
}
func (__ractx *_ra83dc464dCtx) _ra83dc464dCond15() bool {
	return __ractx.v8 != nil
}
