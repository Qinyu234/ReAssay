package bash

import "strings"

func (__ractx *_raca379d88Ctx) _raca379d88Step14() {
	__ractx.v7++
}
func (__ractx *_raca379d88Ctx) _raca379d88Then13() {
	__ractx._raca379d88Step14()
	panic(_raca379d88Loop{id: 1, breakLoop: false})
}
func (__ractx *_raca379d88Ctx) _raca379d88If11() {
	if __ractx._raca379d88Cond12() {
		__ractx._raca379d88Then13()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step15() {
	__ractx.v5.WriteString(__ractx.v0[__ractx.v6:__ractx.v7])
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond17() bool {
	return _raAll(func() bool {
		return __ractx.v7 > 0
	}, func() bool {
		return __ractx.v0[__ractx.v7-1] == '/'
	}, func() bool {
		return strings.HasPrefix(__ractx.v2, "/")
	})
}
func (__ractx *_raca379d88Ctx) _raca379d88Step19() {
	__ractx.v5.WriteString(__ractx.v2[1:])
}
func (__ractx *_raca379d88Ctx) _raca379d88Then18() {
	__ractx._raca379d88Step19()
}
func (__ractx *_raca379d88Ctx) _raca379d88If16() {
	if __ractx._raca379d88Cond17() {
		__ractx._raca379d88Then18()
		return
	} else {
		__ractx._raca379d88Else20()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step21() {
	__ractx.v5.WriteString(__ractx.v2)
}
func (__ractx *_raca379d88Ctx) _raca379d88Else20() {
	__ractx._raca379d88Step21()
}
func (__ractx *_raca379d88Ctx) _raca379d88Step22() {
	__ractx.v7 += len(__ractx.v8.text)
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond24() bool {
	return strings.HasSuffix(__ractx.v8.text, `\`) || strings.HasSuffix(__ractx.v8.text, "/")
}
func (__ractx *_raca379d88Ctx) _raca379d88Step26() {
	__ractx.v5.WriteString("/")
}
func (__ractx *_raca379d88Ctx) _raca379d88Then25() {
	__ractx._raca379d88Step26()
}
func (__ractx *_raca379d88Ctx) _raca379d88If23() {
	if __ractx._raca379d88Cond24() {
		__ractx._raca379d88Then25()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step27() {
	__ractx.v10 = __ractx.v7
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond29() bool {
	return __ractx.v7 < len(__ractx.v0) && isHostPathByte(__ractx.v0[__ractx.v7])
}
func (__ractx *_raca379d88Ctx) _raca379d88Step31() {
	__ractx.v7++
}
func (__ractx *_raca379d88Ctx) _raca379d88Loop30() {
	__ractx._raca379d88Step31()
}
func (__ractx *_raca379d88Ctx) _raca379d88For28() {
	for __ractx._raca379d88Cond29() {
		if _raca379d88RunLoop(2, func() {
			__ractx._raca379d88Loop30()
		}) {
			return
		}
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond33() bool {
	return __ractx.v7 > __ractx.v10
}
func (__ractx *_raca379d88Ctx) _raca379d88Step35() {
	__ractx.v11 = __ractx.v0[__ractx.v10:__ractx.v7]
}
