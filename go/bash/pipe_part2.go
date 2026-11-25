package bash

import "errors"

func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85RangeValue17() {
	__ractx.t20 = __ractx.v7
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond20() bool {
	return __ractx.v8.Kind == Redirect || __ractx.v8.Kind == RedirectAppend
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then21() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("redirect inside a pipe stage")
		panic(_ra9fe2ed85Return)
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If19() {
	if __ractx._ra9fe2ed85Cond20() {
		__ractx._ra9fe2ed85Then21()
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Loop18() {
	__ractx._ra9fe2ed85If19()
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Range16() {
	__ractx._ra9fe2ed85RangeValue17()
	for _, __ractx.v8 = range __ractx.t20 {
		if _ra9fe2ed85RunLoop(3, func() {
			__ractx._ra9fe2ed85Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Loop12() {
	__ractx._ra9fe2ed85If13()
	__ractx._ra9fe2ed85Range16()
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Range10() {
	__ractx._ra9fe2ed85RangeValue11()
	for _, __ractx.v7 = range __ractx.t19 {
		if _ra9fe2ed85RunLoop(2, func() {
			__ractx._ra9fe2ed85Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step22() {
	__ractx.v9, __ractx.v10 = parseAction(__ractx.v3[0])
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond24() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then25() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v10
		panic(_ra9fe2ed85Return)
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If23() {
	if __ractx._ra9fe2ed85Cond24() {
		__ractx._ra9fe2ed85Then25()
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond27() bool {
	return !isStdoutStep(__ractx.v9.kind)
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Then28() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("pipe needs a stdout command on the left")
		panic(_ra9fe2ed85Return)
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85If26() {
	if __ractx._ra9fe2ed85Cond27() {
		__ractx._ra9fe2ed85Then28()
	}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step29() {
	__ractx.v11 = &step{kind: stepPipe, inner: __ractx.v9}
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85RangeValue31() {
	__ractx.t21 = __ractx.v3[1:]
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Step33() {
	__ractx.v14, __ractx.v15 = words(__ractx.v13)
}
func (__ractx *_ra9fe2ed85Ctx) _ra9fe2ed85Cond35() bool {
	return __ractx.v15 != nil
}
