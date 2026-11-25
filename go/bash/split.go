package bash

import "fmt"

func rejectFD(tokens []Token) (result1 error) {
	__ractx := &_rabcfd54f3Ctx{v0: tokens}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rabcfd54f3RecoverReturn(value)
	}()
	defer func() {
		_rabcfd54f3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabcfd54f3Ctx struct {
	v0     []Token
	t1     error
	v2     int
	v3     Token
	v4     Token
	defers []func()
	t6     []Token
}

func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3RangeValue2() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Cond5() bool {
	return __ractx.v3.Kind != Redirect && __ractx.v3.Kind != RedirectAppend
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Then6() {
	panic(_rabcfd54f3Loop{id: 1, breakLoop: false})
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3If4() {
	if __ractx._rabcfd54f3Cond5() {
		__ractx._rabcfd54f3Then6()
	}
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Cond8() bool {
	return __ractx.v2 == 0
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Then9() {
	panic(_rabcfd54f3Loop{id: 1, breakLoop: false})
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3If7() {
	if __ractx._rabcfd54f3Cond8() {
		__ractx._rabcfd54f3Then9()
	}
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Step10() {
	__ractx.v4 = __ractx.v0[__ractx.v2-1]
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Cond12() bool {
	return _raAll(func() bool {
		return __ractx.v4.Kind == Word
	}, func() bool {
		return __ractx.v4.End == __ractx.v3.Pos
	}, func() bool {
		return isAllDigits(__ractx.v4.Text)
	})
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Then13() {
	{
		__ractx.t1 = fmt.Errorf("fd redirect %s> is not supported; only stdout redirection is intercepted", __ractx.v4.Text)
		panic(_rabcfd54f3Return)
	}
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3If11() {
	if __ractx._rabcfd54f3Cond12() {
		__ractx._rabcfd54f3Then13()
	}
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Loop3() {
	__ractx._rabcfd54f3If4()
	__ractx._rabcfd54f3If7()
	__ractx._rabcfd54f3Step10()
	__ractx._rabcfd54f3If11()
}
func (__ractx *_rabcfd54f3Ctx) _rabcfd54f3Range1() {
	__ractx._rabcfd54f3RangeValue2()
	for __ractx.v2, __ractx.v3 = range __ractx.t6 {
		if _rabcfd54f3RunLoop(1, func() {
			__ractx._rabcfd54f3Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_rabcfd54f3Ctx) execute() {
	__ractx._rabcfd54f3Range1()
	{
		__ractx.t1 = nil
		panic(_rabcfd54f3Return)
	}
}

var _rabcfd54f3Return = &struct{}{}
