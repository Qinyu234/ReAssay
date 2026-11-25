package store

import "strconv"

func (__ractx *_raa7a6500dCtx) _raa7a6500dCond19() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIfInit20() {
	__ractx.v10 = __ractx.v3.Err()
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dThen21() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v10
		panic(_raa7a6500dReturn)
	}
}
func (__ractx *_raa7a6500dCtx) _raa7a6500dIf18() {
	__ractx._raa7a6500dIfInit20()
	if __ractx._raa7a6500dCond19() {
		__ractx._raa7a6500dThen21()
	}
}
func (__ractx *_raa7a6500dCtx) execute() {
	__ractx._raa7a6500dStep1()
	__ractx._raa7a6500dIf2()
	{
		deferFn := __ractx.v3.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raa7a6500dStep5()
	__ractx._raa7a6500dFor6()
	__ractx._raa7a6500dIf18()
	{
		__ractx.t1, __ractx.t2 = "s"+strconv.Itoa(__ractx.v5+1), nil
		panic(_raa7a6500dReturn)
	}
}

var _raa7a6500dReturn = &struct{}{}

type _raa7a6500dLoop struct {
	id        int
	breakLoop bool
}

func _raa7a6500dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa7a6500dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa7a6500dReturn {
		panic(value)
	}
}
func _raa7a6500dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa7a6500dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa7a6500dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa7a6500dLoop)
	if !_raa7a6500dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa7a6500dLoopMatches(signal _raa7a6500dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa7a6500dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa7a6500dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
