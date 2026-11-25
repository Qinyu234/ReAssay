package bash

import "strings"

func (__ractx *_raca379d88Ctx) _raca379d88Cond37() bool {
	return __ractx.v8.escaped
}
func (__ractx *_raca379d88Ctx) _raca379d88Step39() {
	__ractx.v11 = strings.ReplaceAll(__ractx.v11, `\\`, "/")
}
func (__ractx *_raca379d88Ctx) _raca379d88Then38() {
	__ractx._raca379d88Step39()
}
func (__ractx *_raca379d88Ctx) _raca379d88If36() {
	if __ractx._raca379d88Cond37() {
		__ractx._raca379d88Then38()
		return
	} else {
		__ractx._raca379d88Else40()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step41() {
	__ractx.v11 = strings.ReplaceAll(__ractx.v11, `\`, "/")
}
func (__ractx *_raca379d88Ctx) _raca379d88Else40() {
	__ractx._raca379d88Step41()
}
func (__ractx *_raca379d88Ctx) _raca379d88Step42() {
	__ractx.v5.WriteString(__ractx.v11)
}
func (__ractx *_raca379d88Ctx) _raca379d88Then34() {
	__ractx._raca379d88Step35()
	__ractx._raca379d88If36()
	__ractx._raca379d88Step42()
}
func (__ractx *_raca379d88Ctx) _raca379d88If32() {
	if __ractx._raca379d88Cond33() {
		__ractx._raca379d88Then34()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step43() {
	__ractx.v6 = __ractx.v7
}
func (__ractx *_raca379d88Ctx) _raca379d88Loop9() {
	__ractx._raca379d88Step10()
	__ractx._raca379d88If11()
	__ractx._raca379d88Step15()
	__ractx._raca379d88If16()
	__ractx._raca379d88Step22()
	__ractx._raca379d88If23()
	__ractx._raca379d88Step27()
	__ractx._raca379d88For28()
	__ractx._raca379d88If32()
	__ractx._raca379d88Step43()
}
func (__ractx *_raca379d88Ctx) _raca379d88For6() {
	__ractx._raca379d88Init7()
	for __ractx._raca379d88Cond8() {
		if _raca379d88RunLoop(1, func() {
			__ractx._raca379d88Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Cond45() bool {
	return __ractx.v6 == 0
}
func (__ractx *_raca379d88Ctx) _raca379d88Then46() {
	{
		__ractx.t3 = __ractx.v0
		panic(_raca379d88Return)
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88If44() {
	if __ractx._raca379d88Cond45() {
		__ractx._raca379d88Then46()
	}
}
func (__ractx *_raca379d88Ctx) _raca379d88Step47() {
	__ractx.v5.WriteString(__ractx.v0[__ractx.v6:])
}
