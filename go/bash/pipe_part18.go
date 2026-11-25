package bash

import "errors"

func _ra8b9d1b51Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseWcFilter(args []string) (result1 stage, result2 error) {
	__ractx := &_ra4381bb9aCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra4381bb9aRecoverReturn(value)
	}()
	defer func() {
		_ra4381bb9aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4381bb9aCtx struct {
	v0     []string
	t1     stage
	t2     error
	v3     stage
	defers []func()
	t5     string
}

func (__ractx *_ra4381bb9aCtx) _ra4381bb9aStep1() {
	__ractx.v3 = stage{verb: "wc", wc: wcAll}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase3() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCaseBody4() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra4381bb9aReturn)
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase5() bool {
	return len(__ractx.v0) == 1
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase8() bool {
	return __ractx.t5 == "-l"
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aStep10() {
	__ractx.v3.wc = wcLines
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCaseBody9() {
	__ractx._ra4381bb9aStep10()
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase11() bool {
	return __ractx.t5 == "-w"
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aStep13() {
	__ractx.v3.wc = wcWords
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCaseBody12() {
	__ractx._ra4381bb9aStep13()
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase14() bool {
	return __ractx.t5 == "-c"
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aStep16() {
	__ractx.v3.wc = wcBytes
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCaseBody15() {
	__ractx._ra4381bb9aStep16()
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aSwitchDefault17() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("wc takes -l, -w or -c")
		panic(_ra4381bb9aReturn)
	}
}
func (__ractx *_ra4381bb9aCtx) _ra4381bb9aCase18() {
	if __ractx._ra4381bb9aCase14() {
		__ractx._ra4381bb9aCaseBody15()
		return
	} else {
		__ractx._ra4381bb9aSwitchDefault17()
	}
}
