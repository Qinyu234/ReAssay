package bash

import "errors"

func (__ractx *_rafce3452eCtx) _rafce3452eThen25() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("wc needs one path")
		panic(_rafce3452eReturn)
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eIf23() {
	if __ractx._rafce3452eCond24() {
		__ractx._rafce3452eThen25()
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eStep26() {
	__ractx.v4, __ractx.v5 = __ractx.v6, true
}
func (__ractx *_rafce3452eCtx) _rafce3452eLoop5() {
	__ractx._rafce3452eIf6()
	__ractx._rafce3452eIf23()
	__ractx._rafce3452eStep26()
}
func (__ractx *_rafce3452eCtx) _rafce3452eRange3() {
	__ractx._rafce3452eRangeValue4()
	for _, __ractx.v6 = range __ractx.t8 {
		if _rafce3452eRunLoop(1, func() {
			__ractx._rafce3452eLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eCond28() bool {
	return !__ractx.v5 || __ractx.v4 == ""
}
func (__ractx *_rafce3452eCtx) _rafce3452eThen29() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("wc needs one path")
		panic(_rafce3452eReturn)
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eIf27() {
	if __ractx._rafce3452eCond28() {
		__ractx._rafce3452eThen29()
	}
}
func (__ractx *_rafce3452eCtx) execute() {
	__ractx._rafce3452eStep1()
	{
		__ractx.v4 = *new(string)
	}
	__ractx._rafce3452eStep2()
	__ractx._rafce3452eRange3()
	__ractx._rafce3452eIf27()
	{
		__ractx.t1, __ractx.t2 = &step{kind: stepWc, path: __ractx.v4, wc: __ractx.v3}, nil
		panic(_rafce3452eReturn)
	}
}

var _rafce3452eReturn = &struct{}{}

type _rafce3452eLoop struct {
	id        int
	breakLoop bool
}

func _rafce3452eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafce3452eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafce3452eReturn {
		panic(value)
	}
}
func _rafce3452eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafce3452eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafce3452eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafce3452eLoop)
	if !_rafce3452eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafce3452eLoopMatches(signal _rafce3452eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
