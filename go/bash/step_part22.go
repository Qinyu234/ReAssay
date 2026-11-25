package bash

import (
	"fmt"
	"strconv"
)

func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step25() {
	__ractx.v11, __ractx.v12 = strconv.ParseUint(__ractx.v10, 10, 64)
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond27() bool {
	return __ractx.v12 != nil
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then28() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("%s -n must be a number", __ractx.v4)
		panic(_rac4e8dc35Return)
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If26() {
	if __ractx._rac4e8dc35Cond27() {
		__ractx._rac4e8dc35Then28()
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step29() {
	__ractx.v5 = __ractx.v11
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then15() {
	__ractx._rac4e8dc35Step16()
	__ractx._rac4e8dc35If17()
	__ractx._rac4e8dc35Step25()
	__ractx._rac4e8dc35If26()
	__ractx._rac4e8dc35Step29()
	panic(_rac4e8dc35Loop{id: 1, breakLoop: false})
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If13() {
	if __ractx._rac4e8dc35Cond14() {
		__ractx._rac4e8dc35Then15()
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond31() bool {
	return __ractx.v7
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then32() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("%s needs one path", __ractx.v4)
		panic(_rac4e8dc35Return)
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If30() {
	if __ractx._rac4e8dc35Cond31() {
		__ractx._rac4e8dc35Then32()
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Step33() {
	__ractx.v6, __ractx.v7 = __ractx.v9, true
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Loop11() {
	__ractx._rac4e8dc35Step12()
	__ractx._rac4e8dc35If13()
	__ractx._rac4e8dc35If30()
	__ractx._rac4e8dc35Step33()
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Post34() {
	__ractx.v8++
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35For8() {
	__ractx._rac4e8dc35Init9()
	for __ractx._rac4e8dc35Cond10() {
		if _rac4e8dc35RunLoop(1, func() {
			__ractx._rac4e8dc35Loop11()
		}) {
			return
		}
		__ractx._rac4e8dc35Post34()
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Cond36() bool {
	return !__ractx.v7 || __ractx.v6 == ""
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35Then37() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("%s needs one path", __ractx.v4)
		panic(_rac4e8dc35Return)
	}
}
func (__ractx *_rac4e8dc35Ctx) _rac4e8dc35If35() {
	if __ractx._rac4e8dc35Cond36() {
		__ractx._rac4e8dc35Then37()
	}
}
