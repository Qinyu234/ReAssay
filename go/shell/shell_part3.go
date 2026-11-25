package shell

import (
	"errors"
	"fmt"
	"strings"
)

func (__ractx *_raa7c01d5aCtx) _raa7c01d5aRange17() {
	__ractx._raa7c01d5aRangeValue18()
	for _, __ractx.v9 = range __ractx.t20 {
		if _raa7c01d5aRunLoop(1, func() {
			__ractx._raa7c01d5aLoop19()
		}) {
			return
		}
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond30() bool {
	return __ractx.v16
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIfInit31() {
	__ractx.v13, __ractx.v14, __ractx.v15, __ractx.v16 = fallbackOpener(__ractx.v1)
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep33() {
	__ractx.v2 = __ractx.v14 + " (default browser, normal tab)"
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond35() bool {
	return __ractx.v17 != nil
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIfInit36() {
	__ractx.v17 = launch(__ractx.v0, __ractx.v13, __ractx.v15)
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen37() {
	{
		__ractx.v2, __ractx.v3 = __ractx.v2, fmt.Errorf("shell: failed to open with %s: %w", __ractx.v13, __ractx.v17)
		panic(_raa7c01d5aReturn)
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf34() {
	__ractx._raa7c01d5aIfInit36()
	if __ractx._raa7c01d5aCond35() {
		__ractx._raa7c01d5aThen37()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen32() {
	__ractx._raa7c01d5aStep33()
	__ractx._raa7c01d5aIf34()
	{
		__ractx.v2, __ractx.v3 = __ractx.v2, nil
		panic(_raa7c01d5aReturn)
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf29() {
	__ractx._raa7c01d5aIfInit31()
	if __ractx._raa7c01d5aCond30() {
		__ractx._raa7c01d5aThen32()
	}
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep38() {
	__ractx.v2 = "open manually (no browser found)"
	__ractx.v18 = "shell: no Edge / Chrome / default browser opener found; open" + " this URL manually: " + __ractx.v1
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aCond40() bool {
	return len(__ractx.v8) > 0
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aStep42() {
	__ractx.v18 += "; tried: " + strings.Join(__ractx.v8, "; ")
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aThen41() {
	__ractx._raa7c01d5aStep42()
}
func (__ractx *_raa7c01d5aCtx) _raa7c01d5aIf39() {
	if __ractx._raa7c01d5aCond40() {
		__ractx._raa7c01d5aThen41()
	}
}
func (__ractx *_raa7c01d5aCtx) execute() {
	__ractx._raa7c01d5aIf1()
	__ractx._raa7c01d5aIf4()
	{
		__ractx.v8 = *new([]string)
	}
	__ractx._raa7c01d5aRange17()
	__ractx._raa7c01d5aIf29()
	__ractx._raa7c01d5aStep38()
	__ractx._raa7c01d5aIf39()
	{
		__ractx.v2, __ractx.v3 = __ractx.v2, errors.New(__ractx.v18)
		panic(_raa7c01d5aReturn)
	}
}

var _raa7c01d5aReturn = &struct{}{}

type _raa7c01d5aLoop struct {
	id        int
	breakLoop bool
}
