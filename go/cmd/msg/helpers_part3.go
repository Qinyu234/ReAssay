package main

import (
	"bufio"
	"os"
	"path/filepath"
	"reassay/store"
	"strings"
)

func loadDotEnv() (result1 string) {
	__ractx := &_ra5e70127dCtx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		_ra5e70127dRecoverReturn(value)
	}()
	defer func() {
		_ra5e70127dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5e70127dCtx struct {
	t0     string
	v1     string
	v2     error
	v3     string
	v4     []byte
	v5     *bufio.Scanner
	v6     string
	v7     string
	v8     string
	v9     bool
	defers []func()
}

func (__ractx *_ra5e70127dCtx) _ra5e70127dStep1() {
	__ractx.v1, __ractx.v2 = os.Getwd()
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dThen4() {
	{
		__ractx.t0 = ""
		panic(_ra5e70127dReturn)
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dIf2() {
	if __ractx._ra5e70127dCond3() {
		__ractx._ra5e70127dThen4()
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep5() {
	__ractx.v3 = store.Root(__ractx.v1)
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep6() {
	__ractx.v4, __ractx.v2 = os.ReadFile(filepath.Join(__ractx.v3, ".env"))
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dCond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dThen9() {
	{
		__ractx.t0 = __ractx.v3
		panic(_ra5e70127dReturn)
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dIf7() {
	if __ractx._ra5e70127dCond8() {
		__ractx._ra5e70127dThen9()
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep10() {
	__ractx.v5 = bufio.NewScanner(strings.NewReader(string(__ractx.v4)))
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dCond12() bool {
	return __ractx.v5.Scan()
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep14() {
	__ractx.v6 = strings.TrimSpace(__ractx.v5.Text())
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dCond16() bool {
	return __ractx.v6 == "" || strings.HasPrefix(__ractx.v6, "#")
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dThen17() {
	panic(_ra5e70127dLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dIf15() {
	if __ractx._ra5e70127dCond16() {
		__ractx._ra5e70127dThen17()
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep18() {
	__ractx.v7, __ractx.v8, __ractx.v9 = strings.Cut(__ractx.v6, "=")
}
