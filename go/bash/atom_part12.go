package bash

import "strings"

func parentOf(virtual string) (result1 string) {
	__ractx := &_racc8758ceCtx{v0: virtual}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_racc8758ceRecoverReturn(value)
	}()
	defer func() {
		_racc8758ceRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racc8758ceCtx struct {
	v0     string
	t1     string
	v2     int
	defers []func()
}

func (__ractx *_racc8758ceCtx) _racc8758ceCond2() bool {
	return __ractx.v0 == "/" || __ractx.v0 == ""
}
func (__ractx *_racc8758ceCtx) _racc8758ceThen3() {
	{
		__ractx.t1 = "/"
		panic(_racc8758ceReturn)
	}
}
func (__ractx *_racc8758ceCtx) _racc8758ceIf1() {
	if __ractx._racc8758ceCond2() {
		__ractx._racc8758ceThen3()
	}
}
func (__ractx *_racc8758ceCtx) _racc8758ceCond5() bool {
	return __ractx.v2 > 0
}
func (__ractx *_racc8758ceCtx) _racc8758ceIfInit6() {
	__ractx.v2 = strings.LastIndex(__ractx.v0, "/")
}
func (__ractx *_racc8758ceCtx) _racc8758ceThen7() {
	{
		__ractx.t1 = __ractx.v0[:__ractx.v2]
		panic(_racc8758ceReturn)
	}
}
func (__ractx *_racc8758ceCtx) _racc8758ceIf4() {
	__ractx._racc8758ceIfInit6()
	if __ractx._racc8758ceCond5() {
		__ractx._racc8758ceThen7()
	}
}
func (__ractx *_racc8758ceCtx) execute() {
	__ractx._racc8758ceIf1()
	__ractx._racc8758ceIf4()
	{
		__ractx.t1 = "/"
		panic(_racc8758ceReturn)
	}
}

var _racc8758ceReturn = &struct{}{}

type _racc8758ceLoop struct {
	id        int
	breakLoop bool
}

func _racc8758ceRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racc8758ceRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racc8758ceReturn {
		panic(value)
	}
}
func _racc8758ceRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racc8758ceRecoverLoop(id, recover())
	}()
	fn()
	return
}
