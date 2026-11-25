package bash

import "reassay/world"

func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step21() {
	__ractx.v5 = append(__ractx.v5, world.Op{Kind: world.KindSedSubst,
		Path: __ractx.v1, From: __ractx.v8, To: __ractx.v8, Content: []byte(__ractx.v9)})
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Loop7() {
	__ractx._racc88c6f5Step8()
	__ractx._racc88c6f5If9()
	{
		__ractx.v9 = *new(string)
	}
	__ractx._racc88c6f5If12()
	__ractx._racc88c6f5If18()
	__ractx._racc88c6f5Step21()
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Range5() {
	__ractx._racc88c6f5RangeValue6()
	for __ractx.v6, __ractx.v7 = range __ractx.t14 {
		if _racc88c6f5RunLoop(1, func() {
			__ractx._racc88c6f5Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5CaseBody4() {
	{
		__ractx.v5 = *new([]world.Op)
	}
	__ractx._racc88c6f5Range5()
	{
		__ractx.t3 = __ractx.v5
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case22() bool {
	return __ractx.t13 == sedDelete
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond25() bool {
	return __ractx.v2.from > __ractx.v4
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then26() {
	{
		__ractx.t3 = nil
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If24() {
	if __ractx._racc88c6f5Cond25() {
		__ractx._racc88c6f5Then26()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step27() {
	__ractx.v10 = min(__ractx.v2.to, __ractx.v4)
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5CaseBody23() {
	__ractx._racc88c6f5If24()
	__ractx._racc88c6f5Step27()
	{
		__ractx.t3 = []world.Op{{Kind: world.KindSedDelete, Path: __ractx.v1, From: __ractx.v2.from, To: __ractx.v10}}
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case28() bool {
	return __ractx.t13 == sedChange
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond31() bool {
	return __ractx.v2.from > __ractx.v4
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then32() {
	{
		__ractx.t3 = nil
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If30() {
	if __ractx._racc88c6f5Cond31() {
		__ractx._racc88c6f5Then32()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step33() {
	__ractx.v11 = min(__ractx.v2.to, __ractx.v4)
}
