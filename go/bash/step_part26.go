package bash

import "errors"

func _rafce3452eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafce3452eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseFind(args []string) (result1 *step, result2 error) {
	__ractx := &_ra2a16ff5fCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra2a16ff5fRecoverReturn(value)
	}()
	defer func() {
		_ra2a16ff5fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2a16ff5fCtx struct {
	v0     []string
	t1     *step
	t2     error
	v3     *step
	v4     bool
	v5     bool
	v6     int
	v7     string
	defers []func()
}

func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep1() {
	__ractx.v3 = &step{kind: stepFind}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep2() {
	__ractx.v4 = false
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep3() {
	__ractx.v5 = false
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fInit5() {
	__ractx.v6 = 0
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCond6() bool {
	return __ractx.v6 < len(__ractx.v0)
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep8() {
	__ractx.v7 = __ractx.v0[__ractx.v6]
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCase10() bool {
	return __ractx.v7 == "-name"
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCond13() bool {
	return !__ractx.v4
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fThen14() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("find needs DIR before -name (paths precede expression)")
		panic(_ra2a16ff5fReturn)
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fIf12() {
	if __ractx._ra2a16ff5fCond13() {
		__ractx._ra2a16ff5fThen14()
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCond16() bool {
	return __ractx.v5
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fThen17() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("find -name given twice")
		panic(_ra2a16ff5fReturn)
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fIf15() {
	if __ractx._ra2a16ff5fCond16() {
		__ractx._ra2a16ff5fThen17()
	}
}
