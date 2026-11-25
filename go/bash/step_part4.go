package bash

import "errors"

func splitRedirect(tokens []Token) (head []Token, target string, appendTo, found bool, err error) {
	__ractx := &_raa6156026Ctx{v0: tokens}
	defer func() {
		value := recover()
		head = __ractx.v1
		target = __ractx.v2
		appendTo = __ractx.v3
		found = __ractx.v4
		err = __ractx.v5
		_raa6156026RecoverReturn(value)
	}()
	defer func() {
		_raa6156026RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa6156026Ctx struct {
	v0     []Token
	v1     []Token
	v2     string
	v3     bool
	v4     bool
	v5     error
	v6     int
	v7     int
	v8     Token
	v9     Token
	defers []func()
	t11    []Token
}

func (__ractx *_raa6156026Ctx) _raa6156026Step1() {
	__ractx.v6 = -1
}
func (__ractx *_raa6156026Ctx) _raa6156026RangeValue3() {
	__ractx.t11 = __ractx.v0
}
func (__ractx *_raa6156026Ctx) _raa6156026Cond6() bool {
	return __ractx.v8.Kind != Redirect && __ractx.v8.Kind != RedirectAppend
}
func (__ractx *_raa6156026Ctx) _raa6156026Then7() {
	panic(_raa6156026Loop{id: 1, breakLoop: false})
}
func (__ractx *_raa6156026Ctx) _raa6156026If5() {
	if __ractx._raa6156026Cond6() {
		__ractx._raa6156026Then7()
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026Cond9() bool {
	return __ractx.v6 >= 0
}
func (__ractx *_raa6156026Ctx) _raa6156026Then10() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = nil,
			"", false, false, errors.New("redirect needs one target after the command")
		panic(_raa6156026Return)
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026If8() {
	if __ractx._raa6156026Cond9() {
		__ractx._raa6156026Then10()
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026Step11() {
	__ractx.v6 = __ractx.v7
}
func (__ractx *_raa6156026Ctx) _raa6156026Step12() {
	__ractx.v3 = __ractx.v8.Kind == RedirectAppend
}
func (__ractx *_raa6156026Ctx) _raa6156026Loop4() {
	__ractx._raa6156026If5()
	__ractx._raa6156026If8()
	__ractx._raa6156026Step11()
	__ractx._raa6156026Step12()
}
func (__ractx *_raa6156026Ctx) _raa6156026Range2() {
	__ractx._raa6156026RangeValue3()
	for __ractx.v7, __ractx.v8 = range __ractx.t11 {
		if _raa6156026RunLoop(1, func() {
			__ractx._raa6156026Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026Cond14() bool {
	return __ractx.v6 < 0
}
