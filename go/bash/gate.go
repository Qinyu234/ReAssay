package bash

func (a Atom) Blocked() (result1 bool) {
	__ractx := &_ra7fb2ac4eCtx{v0: a}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra7fb2ac4eRecoverReturn(value)
	}()
	defer func() {
		_ra7fb2ac4eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7fb2ac4eCtx struct {
	v0     Atom
	t1     bool
	v2     *scope
	defers []func()
}

func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eInit2() {
	__ractx.v2 = __ractx.v0.scope
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eCond6() bool {
	return __ractx.v2.entered || atomEnters(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eThen7() {
	panic(_ra7fb2ac4eLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eIf5() {
	if __ractx._ra7fb2ac4eCond6() {
		__ractx._ra7fb2ac4eThen7()
	}
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eLoop4() {
	__ractx._ra7fb2ac4eIf5()
	{
		__ractx.t1 = true
		panic(_ra7fb2ac4eReturn)
	}
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4ePost8() {
	__ractx.v2 = __ractx.v2.parent
}
func (__ractx *_ra7fb2ac4eCtx) _ra7fb2ac4eFor1() {
	__ractx._ra7fb2ac4eInit2()
	for __ractx._ra7fb2ac4eCond3() {
		if _ra7fb2ac4eRunLoop(1, func() {
			__ractx._ra7fb2ac4eLoop4()
		}) {
			return
		}
		__ractx._ra7fb2ac4ePost8()
	}
}
func (__ractx *_ra7fb2ac4eCtx) execute() {
	__ractx._ra7fb2ac4eFor1()
	{
		__ractx.t1 = false
		panic(_ra7fb2ac4eReturn)
	}
}

var _ra7fb2ac4eReturn = &struct{}{}

type _ra7fb2ac4eLoop struct {
	id        int
	breakLoop bool
}

func _ra7fb2ac4eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7fb2ac4eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7fb2ac4eReturn {
		panic(value)
	}
}
func _ra7fb2ac4eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7fb2ac4eRecoverLoop(id, recover())
	}()
	fn()
	return
}
