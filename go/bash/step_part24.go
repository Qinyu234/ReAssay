package bash

import (
	"errors"
	"strings"
)

func (__ractx *_rafce3452eCtx) _rafce3452eStep1() {
	__ractx.v3 = wcAll
}
func (__ractx *_rafce3452eCtx) _rafce3452eStep2() {
	__ractx.v5 = false
}
func (__ractx *_rafce3452eCtx) _rafce3452eRangeValue4() {
	__ractx.t8 = __ractx.v0
}
func (__ractx *_rafce3452eCtx) _rafce3452eCond7() bool {
	return strings.HasPrefix(__ractx.v6, "-") && len(__ractx.v6) > 1
}
func (__ractx *_rafce3452eCtx) _rafce3452eCase10() bool {
	return __ractx.t9 == "-l"
}
func (__ractx *_rafce3452eCtx) _rafce3452eStep12() {
	__ractx.v3 = wcLines
}
func (__ractx *_rafce3452eCtx) _rafce3452eCaseBody11() {
	__ractx._rafce3452eStep12()
}
func (__ractx *_rafce3452eCtx) _rafce3452eCase13() bool {
	return __ractx.t9 == "-w"
}
func (__ractx *_rafce3452eCtx) _rafce3452eStep15() {
	__ractx.v3 = wcWords
}
func (__ractx *_rafce3452eCtx) _rafce3452eCaseBody14() {
	__ractx._rafce3452eStep15()
}
func (__ractx *_rafce3452eCtx) _rafce3452eCase16() bool {
	return __ractx.t9 == "-c"
}
func (__ractx *_rafce3452eCtx) _rafce3452eStep18() {
	__ractx.v3 = wcBytes
}
func (__ractx *_rafce3452eCtx) _rafce3452eCaseBody17() {
	__ractx._rafce3452eStep18()
}
func (__ractx *_rafce3452eCtx) _rafce3452eSwitchDefault19() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("wc supports only -l/-w/-c")
		panic(_rafce3452eReturn)
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eCase20() {
	if __ractx._rafce3452eCase16() {
		__ractx._rafce3452eCaseBody17()
		return
	} else {
		__ractx._rafce3452eSwitchDefault19()
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eCase21() {
	if __ractx._rafce3452eCase13() {
		__ractx._rafce3452eCaseBody14()
		return
	} else {
		__ractx._rafce3452eCase20()
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eCase22() {
	if __ractx._rafce3452eCase10() {
		__ractx._rafce3452eCaseBody11()
		return
	} else {
		__ractx._rafce3452eCase21()
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eSwitch9() {
	__ractx.t9 = __ractx.v6
	__ractx._rafce3452eCase22()
}
func (__ractx *_rafce3452eCtx) _rafce3452eThen8() {
	__ractx._rafce3452eSwitch9()
	panic(_rafce3452eLoop{id: 1, breakLoop: false})
}
func (__ractx *_rafce3452eCtx) _rafce3452eIf6() {
	if __ractx._rafce3452eCond7() {
		__ractx._rafce3452eThen8()
	}
}
func (__ractx *_rafce3452eCtx) _rafce3452eCond24() bool {
	return __ractx.v5
}
