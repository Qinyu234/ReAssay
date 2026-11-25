package hlc

import "os"

func (__ractx *_raa21d479cCtx) _raa21d479cIfInit15() {
	__ractx.v7 = os.MkdirAll(__ractx.v0, 0o755)
}
func (__ractx *_raa21d479cCtx) _raa21d479cThen16() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v7
		panic(_raa21d479cReturn)
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cIf13() {
	__ractx._raa21d479cIfInit15()
	if __ractx._raa21d479cCond14() {
		__ractx._raa21d479cThen16()
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cStep17() {
	__ractx.v8, __ractx.v5 = randomID()
}
func (__ractx *_raa21d479cCtx) _raa21d479cCond19() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa21d479cCtx) _raa21d479cThen20() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v5
		panic(_raa21d479cReturn)
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cIf18() {
	if __ractx._raa21d479cCond19() {
		__ractx._raa21d479cThen20()
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cCond22() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raa21d479cCtx) _raa21d479cIfInit23() {
	__ractx.v9 = os.WriteFile(__ractx.v3, []byte(__ractx.v8+"\n"), 0o600)
}
func (__ractx *_raa21d479cCtx) _raa21d479cThen24() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v9
		panic(_raa21d479cReturn)
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cIf21() {
	__ractx._raa21d479cIfInit23()
	if __ractx._raa21d479cCond22() {
		__ractx._raa21d479cThen24()
	}
}
func (__ractx *_raa21d479cCtx) execute() {
	__ractx._raa21d479cStep1()
	__ractx._raa21d479cIf2()
	__ractx._raa21d479cIf13()
	__ractx._raa21d479cStep17()
	__ractx._raa21d479cIf18()
	__ractx._raa21d479cIf21()
	{
		__ractx.t1, __ractx.t2 = __ractx.v8, nil
		panic(_raa21d479cReturn)
	}
}

var _raa21d479cReturn = &struct{}{}

type _raa21d479cLoop struct {
	id        int
	breakLoop bool
}

func _raa21d479cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa21d479cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa21d479cReturn {
		panic(value)
	}
}
func _raa21d479cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa21d479cRecoverLoop(id, recover())
	}()
	fn()
	return
}
