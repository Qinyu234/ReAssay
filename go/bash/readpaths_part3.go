package bash

import "strings"

type _ra6bcaccbaCtx struct {
	v0     string
	t1     Mount
	t2     bool
	v3     []string
	v4     Mount
	defers []func()
}

func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaCond2() bool {
	return !strings.HasPrefix(__ractx.v0, "/")
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaThen3() {
	{
		__ractx.t1, __ractx.t2 = Mount{}, false
		panic(_ra6bcaccbaReturn)
	}
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaIf1() {
	if __ractx._ra6bcaccbaCond2() {
		__ractx._ra6bcaccbaThen3()
	}
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaStep4() {
	__ractx.v3 = strings.Split(strings.TrimPrefix(__ractx.v0, "/"), "/")
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaCond6() bool {
	return _raAny(func() bool {
		return len(__ractx.v3) < 2
	}, func() bool {
		return __ractx.v3[0] == ""
	}, func() bool {
		return __ractx.v3[1] == ""
	})
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaThen7() {
	{
		__ractx.t1, __ractx.t2 = Mount{}, false
		panic(_ra6bcaccbaReturn)
	}
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaIf5() {
	if __ractx._ra6bcaccbaCond6() {
		__ractx._ra6bcaccbaThen7()
	}
}
func (__ractx *_ra6bcaccbaCtx) _ra6bcaccbaStep8() {
	__ractx.v4 = Mount{Owner: __ractx.v3[0], Project: __ractx.v3[1]}
}
func (__ractx *_ra6bcaccbaCtx) execute() {
	__ractx._ra6bcaccbaIf1()
	__ractx._ra6bcaccbaStep4()
	__ractx._ra6bcaccbaIf5()
	__ractx._ra6bcaccbaStep8()
	{
		__ractx.t1, __ractx.t2 = __ractx.v4, __ractx.v4.Valid()
		panic(_ra6bcaccbaReturn)
	}
}

var _ra6bcaccbaReturn = &struct{}{}

type _ra6bcaccbaLoop struct {
	id        int
	breakLoop bool
}

func _ra6bcaccbaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6bcaccbaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6bcaccbaReturn {
		panic(value)
	}
}
func _ra6bcaccbaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6bcaccbaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6bcaccbaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6bcaccbaLoop)
	if !_ra6bcaccbaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6bcaccbaLoopMatches(signal _ra6bcaccbaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
