package bash

import "errors"

func parsePipeline(tokens []Token) (result1 *step, result2 error) {
	__ractx := &_ra9fe2ed85Ctx{v0: tokens}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra9fe2ed85RecoverReturn(value)
	}()
	defer func() {
		_ra9fe2ed85RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9fe2ed85Ctx struct {
	v0     []Token
	t1     *step
	t2     error
	v3     [][]Token
	v4     int
	v5     int
	v6     Token
	v7     []Token
	v8     Token
	v9     *step
	v10    error
	v11    *step
	v12    int
	v13    []Token
	v14    []string
	v15    error
	v16    stage
	defers []func()
	t18    []Token
	t19    [][]Token
	t20    []Token
	t21    [][]Token
}

func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step1() {
	__ractx.v4 = 0
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85RangeValue3() {
	__ractx.t18 = __ractx.v0
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond6() bool {
	return __ractx.v6.Kind != Pipe
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then7() {
	panic(_ra9fe2ed85Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If5() {
	if __ractx._ra9fe2ed85Cond6() {
		__ractx._ra9fe2ed85Then7()
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step8() {
	__ractx.v3 = append(__ractx.v3, __ractx.v0[__ractx.v4:__ractx.v5])
	__ractx.v4 = __ractx.v5 + 1
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Loop4() {
	__ractx._ra9fe2ed85If5()
	__ractx._ra9fe2ed85Step8()
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Range2() {
	__ractx._ra9fe2ed85RangeValue3()
	for __ractx.v5, __ractx.v6 = range __ractx.t18 {
		if _ra9fe2ed85RunLoop(1, func() {
			__ractx._ra9fe2ed85Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step9() {
	__ractx.v3 = append(__ractx.v3, __ractx.v0[__ractx.v4:])
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85RangeValue11() {
	__ractx.t19 = __ractx.v3
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond14() bool {
	return len(__ractx.v7) == 0
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then15() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("pipe needs a command on both sides")
		panic(_ra9fe2ed85Return)
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If13() {
	if __ractx._ra9fe2ed85Cond14() {
		__ractx._ra9fe2ed85Then15()
	}
}
