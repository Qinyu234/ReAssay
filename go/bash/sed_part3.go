package bash

import "strconv"

func (__ractx *_ra1e098199Ctx) _ra1e098199Cond31() bool {
	return __ractx.v8 == 0
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then32() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedRangeSecond
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If30() {
	if __ractx._ra1e098199Cond31() {
		__ractx._ra1e098199Then32()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step33() {
	__ractx.v7, __ractx.v5 = strconv.ParseUint(__ractx.v6[:__ractx.v8], 10, 64)
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond35() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then36() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedBadLine
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If34() {
	if __ractx._ra1e098199Cond35() {
		__ractx._ra1e098199Then36()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond38() bool {
	return __ractx.v7 < __ractx.v4
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then39() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedRangeBack
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If37() {
	if __ractx._ra1e098199Cond38() {
		__ractx._ra1e098199Then39()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step40() {
	__ractx.v6 = __ractx.v6[__ractx.v8:]
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then23() {
	__ractx._ra1e098199Step24()
	__ractx._ra1e098199Step25()
	__ractx._ra1e098199For26()
	__ractx._ra1e098199If30()
	__ractx._ra1e098199Step33()
	__ractx._ra1e098199If34()
	__ractx._ra1e098199If37()
	__ractx._ra1e098199Step40()
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If21() {
	if __ractx._ra1e098199Cond22() {
		__ractx._ra1e098199Then23()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond42() bool {
	return __ractx.v6 == ""
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then43() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedUnsupported
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If41() {
	if __ractx._ra1e098199Cond42() {
		__ractx._ra1e098199Then43()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step44() {
	__ractx.v9, __ractx.v10 = __ractx.v6[0], __ractx.v6[1:]
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case46() bool {
	return __ractx.t14 == 'd'
}
