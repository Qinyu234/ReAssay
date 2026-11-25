package bash

import (
	"fmt"
	"strings"
)

func (__ractx *_rae17e759fCtx) _rae17e759fRangeValue16() {
	__ractx.t17 = splitTextLines(string(__ractx.v11))
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond19() bool {
	return lineMatches(__ractx.v14, __ractx.v1, __ractx.v3)
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond22() bool {
	return __ractx.v3.lineNumbers
}
func (__ractx *_rae17e759fCtx) _rae17e759fStep24() {
	__ractx.v9 = append(__ractx.v9, fmt.Sprintf("%s:%d:%s", __ractx.v10, __ractx.v13+1, __ractx.v14))
}
func (__ractx *_rae17e759fCtx) _rae17e759fThen23() {
	__ractx._rae17e759fStep24()
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf21() {
	if __ractx._rae17e759fCond22() {
		__ractx._rae17e759fThen23()
		return
	} else {
		__ractx._rae17e759fElse25()
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fStep26() {
	__ractx.v9 = append(__ractx.v9, fmt.Sprintf("%s:%s", __ractx.v10, __ractx.v14))
}
func (__ractx *_rae17e759fCtx) _rae17e759fElse25() {
	__ractx._rae17e759fStep26()
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond28() bool {
	return len(__ractx.v9) >= 500
}
func (__ractx *_rae17e759fCtx) _rae17e759fStep30() {
	__ractx.v9 = append(__ractx.v9, "(more than 500 matches; truncated)")
}
func (__ractx *_rae17e759fCtx) _rae17e759fThen29() {
	__ractx._rae17e759fStep30()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = strings.Join(__ractx.v9, "\n")+"\n", nil, nil
		panic(_rae17e759fReturn)
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf27() {
	if __ractx._rae17e759fCond28() {
		__ractx._rae17e759fThen29()
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fThen20() {
	__ractx._rae17e759fIf21()
	__ractx._rae17e759fIf27()
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf18() {
	if __ractx._rae17e759fCond19() {
		__ractx._rae17e759fThen20()
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fLoop17() {
	__ractx._rae17e759fIf18()
}
func (__ractx *_rae17e759fCtx) _rae17e759fRange15() {
	__ractx._rae17e759fRangeValue16()
	for __ractx.v13, __ractx.v14 = range __ractx.t17 {
		if _rae17e759fRunLoop(2, func() {
			__ractx._rae17e759fLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fLoop7() {
	__ractx._rae17e759fIf8()
	__ractx._rae17e759fStep11()
	__ractx._rae17e759fIf12()
	__ractx._rae17e759fRange15()
}
func (__ractx *_rae17e759fCtx) _rae17e759fRange5() {
	__ractx._rae17e759fRangeValue6()
	for _, __ractx.v10 = range __ractx.t16 {
		if _rae17e759fRunLoop(1, func() {
			__ractx._rae17e759fLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond32() bool {
	return len(__ractx.v9) == 0
}
