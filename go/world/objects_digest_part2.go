package world

import "strings"

func isDigest(text string) (result1 bool) {
	__ractx := &_ra8edf0d5cCtx{v0: text}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra8edf0d5cRecoverReturn(value)
	}()
	defer func() {
		_ra8edf0d5cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8edf0d5cCtx struct {
	v0     string
	t1     bool
	v2     rune
	defers []func()
	t4     string
}

func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cCond2() bool {
	return len(__ractx.v0) != 64
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cThen3() {
	{
		__ractx.t1 = false
		panic(_ra8edf0d5cReturn)
	}
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cIf1() {
	if __ractx._ra8edf0d5cCond2() {
		__ractx._ra8edf0d5cThen3()
	}
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cRangeValue5() {
	__ractx.t4 = __ractx.v0
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cCond8() bool {
	return !strings.ContainsRune("0123456789abcdefABCDEF", __ractx.v2)
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cThen9() {
	{
		__ractx.t1 = false
		panic(_ra8edf0d5cReturn)
	}
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cIf7() {
	if __ractx._ra8edf0d5cCond8() {
		__ractx._ra8edf0d5cThen9()
	}
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cLoop6() {
	__ractx._ra8edf0d5cIf7()
}
func (__ractx *_ra8edf0d5cCtx) _ra8edf0d5cRange4() {
	__ractx._ra8edf0d5cRangeValue5()
	for _, __ractx.v2 = range __ractx.t4 {
		if _ra8edf0d5cRunLoop(1, func() {
			__ractx._ra8edf0d5cLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra8edf0d5cCtx) execute() {
	__ractx._ra8edf0d5cIf1()
	__ractx._ra8edf0d5cRange4()
	{
		__ractx.t1 = true
		panic(_ra8edf0d5cReturn)
	}
}

var _ra8edf0d5cReturn = &struct{}{}

type _ra8edf0d5cLoop struct {
	id        int
	breakLoop bool
}

func _ra8edf0d5cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8edf0d5cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8edf0d5cReturn {
		panic(value)
	}
}
