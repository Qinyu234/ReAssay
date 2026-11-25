package bash

import "testing"

func wordList(t *testing.T, line string) (result1 []string) {
	__ractx := &_rafbcc27ddCtx{v0: t, v1: line}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rafbcc27ddRecoverReturn(value)
	}()
	defer func() {
		_rafbcc27ddRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafbcc27ddCtx struct {
	v0     *testing.T
	v1     string
	t2     []string
	v3     []Token
	v4     error
	v5     []string
	v6     Token
	defers []func()
	t8     []Token
}

func (__ractx *_rafbcc27ddCtx) _rafbcc27ddStep1() {
	__ractx.v0.Helper()
	__ractx.v3, __ractx.v4 = Split(__ractx.v1)
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddStep5() {
	__ractx.v0.Fatalf("Split(%q): %v", __ractx.v1, __ractx.v4)
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddThen4() {
	__ractx._rafbcc27ddStep5()
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddIf2() {
	if __ractx._rafbcc27ddCond3() {
		__ractx._rafbcc27ddThen4()
	}
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddStep6() {
	__ractx.v5 = make([]string, 0, len(__ractx.v3))
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddRangeValue8() {
	__ractx.t8 = __ractx.v3
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddCond11() bool {
	return __ractx.v6.Kind != Word
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddStep13() {
	__ractx.v0.Fatalf("Split(%q): expected word, got kind %d", __ractx.v1, __ractx.v6.Kind)
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddThen12() {
	__ractx._rafbcc27ddStep13()
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddIf10() {
	if __ractx._rafbcc27ddCond11() {
		__ractx._rafbcc27ddThen12()
	}
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddStep14() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6.Text)
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddLoop9() {
	__ractx._rafbcc27ddIf10()
	__ractx._rafbcc27ddStep14()
}
func (__ractx *_rafbcc27ddCtx) _rafbcc27ddRange7() {
	__ractx._rafbcc27ddRangeValue8()
	for _, __ractx.v6 = range __ractx.t8 {
		if _rafbcc27ddRunLoop(1, func() {
			__ractx._rafbcc27ddLoop9()
		}) {
			return
		}
	}
}
func (__ractx *_rafbcc27ddCtx) execute() {
	__ractx._rafbcc27ddStep1()
	__ractx._rafbcc27ddIf2()
	__ractx._rafbcc27ddStep6()
	__ractx._rafbcc27ddRange7()
	{
		__ractx.t2 = __ractx.v5
		panic(_rafbcc27ddReturn)
	}
}
