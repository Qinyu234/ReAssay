package configuration

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func (__ractx *_rac9f64d01Ctx) _rac9f64d01If13() {
	if __ractx._rac9f64d01Cond14() {
		__ractx._rac9f64d01Then15()
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01RangeValue17() {
	__ractx.t10 = __ractx.v0.Instructions
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Step19() {
	__ractx.v7 = fmt.Sprintf("instructions[%d]", __ractx.v5)
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond21() bool {
	return strings.TrimSpace(__ractx.v6) == ""
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then22() {
	{
		__ractx.t1 = &ValidationError{Field: __ractx.v7, Reason: "must not be empty"}
		panic(_rac9f64d01Return)
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01If20() {
	if __ractx._rac9f64d01Cond21() {
		__ractx._rac9f64d01Then22()
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond24() bool {
	return utf8.RuneCountInString(__ractx.v6) > 200
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then25() {
	{
		__ractx.t1 = &ValidationError{Field: __ractx.v7, Reason: "must be at most 200 characters"}
		panic(_rac9f64d01Return)
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01If23() {
	if __ractx._rac9f64d01Cond24() {
		__ractx._rac9f64d01Then25()
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Loop18() {
	__ractx._rac9f64d01Step19()
	__ractx._rac9f64d01If20()
	__ractx._rac9f64d01If23()
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Range16() {
	__ractx._rac9f64d01RangeValue17()
	for __ractx.v5, __ractx.v6 = range __ractx.t10 {
		if _rac9f64d01RunLoop(1, func() {
			__ractx._rac9f64d01Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01IfInit28() {
	__ractx.v8 = validateComponents(__ractx.v0.Components)
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then29() {
	{
		__ractx.t1 = __ractx.v8
		panic(_rac9f64d01Return)
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01If26() {
	__ractx._rac9f64d01IfInit28()
	if __ractx._rac9f64d01Cond27() {
		__ractx._rac9f64d01Then29()
	}
}
func (__ractx *_rac9f64d01Ctx) execute() {
	__ractx._rac9f64d01If1()
	__ractx._rac9f64d01If5()
	__ractx._rac9f64d01If9()
	__ractx._rac9f64d01If13()
	__ractx._rac9f64d01Range16()
	__ractx._rac9f64d01If26()
	{
		__ractx.t1 = validateBudgetParams(__ractx.v0.Budget, __ractx.v0.Params)
		panic(_rac9f64d01Return)
	}
}

var _rac9f64d01Return = &struct{}{}

type _rac9f64d01Loop struct {
	id        int
	breakLoop bool
}
