package cases

import (
	"fmt"
	"strings"
)

func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step20() {
	fmt.Fprintf(__ractx.v4, "  run %s: %s\n", __ractx.v7.Name, strings.Join(__ractx.v7.Argv, " "))
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Then19() {
	__ractx._raf7075cd0Step20()
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0If17() {
	if __ractx._raf7075cd0Cond18() {
		__ractx._raf7075cd0Then19()
	}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step21() {
	__ractx.v10, __ractx.v11, __ractx.v12 = execute(__ractx.v0, __ractx.v1, __ractx.v7)
	__ractx.v8.ExitCode = __ractx.v10
	__ractx.v8.Output = tail(__ractx.v11)
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Cond23() bool {
	return __ractx.v12 != nil
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step25() {
	__ractx.v8.Status = "failed"
	__ractx.v5.Commands = append(__ractx.v5.Commands, __ractx.v8)
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Then24() {
	__ractx._raf7075cd0Step25()
	{
		__ractx.t6 = commandError(__ractx.v2, __ractx.v7.Name, __ractx.v12, __ractx.v8.Output)
		panic(_raf7075cd0Return)
	}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0If22() {
	if __ractx._raf7075cd0Cond23() {
		__ractx._raf7075cd0Then24()
	}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step26() {
	__ractx.v8.Status = "passed"
	__ractx.v5.Commands = append(__ractx.v5.Commands, __ractx.v8)
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Loop3() {
	__ractx._raf7075cd0Step4()
	__ractx._raf7075cd0If5()
	__ractx._raf7075cd0If17()
	__ractx._raf7075cd0Step21()
	__ractx._raf7075cd0If22()
	__ractx._raf7075cd0Step26()
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Range1() {
	__ractx._raf7075cd0RangeValue2()
	for _, __ractx.v7 = range __ractx.t14 {
		if _raf7075cd0RunLoop(1, func() {
			__ractx._raf7075cd0Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raf7075cd0Ctx) execute() {
	__ractx._raf7075cd0Range1()
	{
		__ractx.t6 = nil
		panic(_raf7075cd0Return)
	}
}

var _raf7075cd0Return = &struct{}{}

type _raf7075cd0Loop struct {
	id        int
	breakLoop bool
}

func _raf7075cd0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf7075cd0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf7075cd0Return {
		panic(value)
	}
}
