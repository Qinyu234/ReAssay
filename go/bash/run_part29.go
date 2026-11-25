package bash

import "strings"

func (__ractx *_raee23e28fCtx) _raee23e28fStep14() {
	__ractx.v9 += "/"
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen13() {
	__ractx._raee23e28fStep14()
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf11() {
	if __ractx._raee23e28fCond12() {
		__ractx._raee23e28fThen13()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fRangeValue16() {
	__ractx.t15 = __ractx.v6
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond19() bool {
	return __ractx.v9 != "" && !strings.HasPrefix(__ractx.v11, __ractx.v9)
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen20() {
	panic(_raee23e28fLoop{id: 1, breakLoop: false})
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf18() {
	if __ractx._raee23e28fCond19() {
		__ractx._raee23e28fThen20()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep21() {
	__ractx.v12 = __ractx.v11
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond23() bool {
	return __ractx.v9 != ""
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep25() {
	__ractx.v12 = strings.TrimPrefix(__ractx.v11, __ractx.v9)
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen24() {
	__ractx._raee23e28fStep25()
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf22() {
	if __ractx._raee23e28fCond23() {
		__ractx._raee23e28fThen24()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond27() bool {
	return __ractx.v2 != "" && !segmentMatch(__ractx.v2, __ractx.v12)
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen28() {
	panic(_raee23e28fLoop{id: 1, breakLoop: false})
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf26() {
	if __ractx._raee23e28fCond27() {
		__ractx._raee23e28fThen28()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep29() {
	__ractx.v13 = __ractx.v11
}
func (__ractx *_raee23e28fCtx) _raee23e28fCond31() bool {
	return __ractx.v8 != ""
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep33() {
	__ractx.v13 = __ractx.v8 + "/" + __ractx.v12
}
func (__ractx *_raee23e28fCtx) _raee23e28fThen32() {
	__ractx._raee23e28fStep33()
}
func (__ractx *_raee23e28fCtx) _raee23e28fIf30() {
	if __ractx._raee23e28fCond31() {
		__ractx._raee23e28fThen32()
	}
}
func (__ractx *_raee23e28fCtx) _raee23e28fStep34() {
	__ractx.v10 = append(__ractx.v10, __ractx.v13)
}
func (__ractx *_raee23e28fCtx) _raee23e28fLoop17() {
	__ractx._raee23e28fIf18()
	__ractx._raee23e28fStep21()
	__ractx._raee23e28fIf22()
	__ractx._raee23e28fIf26()
	__ractx._raee23e28fStep29()
	__ractx._raee23e28fIf30()
	__ractx._raee23e28fStep34()
}
