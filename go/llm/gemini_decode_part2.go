package llm

import (
	"fmt"
	"strings"
)

func (__ractx *_raf7021db3Ctx) _raf7021db3Range8() {
	__ractx._raf7021db3RangeValue9()
	for _, __ractx.v6 = range __ractx.t9 {
		if _raf7021db3RunLoop(1, func() {
			__ractx._raf7021db3Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Cond16() bool {
	return __ractx.v5.Len() == 0
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Then17() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("response has no text: %s", snippet(__ractx.v0))
		panic(_raf7021db3Return)
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3If15() {
	if __ractx._raf7021db3Cond16() {
		__ractx._raf7021db3Then17()
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Step18() {
	__ractx.v7 = &Response{Text: __ractx.v5.String(), Model: __ractx.v3.ModelVersion}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Cond20() bool {
	return __ractx.v3.UsageMetadata != nil
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Step22() {
	__ractx.v7.Usage = __ractx.v3.UsageMetadata.usage()
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Then21() {
	__ractx._raf7021db3Step22()
}
func (__ractx *_raf7021db3Ctx) _raf7021db3If19() {
	if __ractx._raf7021db3Cond20() {
		__ractx._raf7021db3Then21()
	}
}
func (__ractx *_raf7021db3Ctx) execute() {
	{
		__ractx.v3 = *new(geminiReply)
	}
	__ractx._raf7021db3If1()
	__ractx._raf7021db3If5()
	{
		__ractx.v5 = *new(strings.Builder)
	}
	__ractx._raf7021db3Range8()
	__ractx._raf7021db3If15()
	__ractx._raf7021db3Step18()
	__ractx._raf7021db3If19()
	{
		__ractx.t1, __ractx.t2 = __ractx.v7, nil
		panic(_raf7021db3Return)
	}
}

var _raf7021db3Return = &struct{}{}

type _raf7021db3Loop struct {
	id        int
	breakLoop bool
}

func _raf7021db3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf7021db3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf7021db3Return {
		panic(value)
	}
}
func _raf7021db3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf7021db3RecoverLoop(id, recover())
	}()
	fn()
	return
}
