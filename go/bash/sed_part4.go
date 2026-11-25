package bash

func (__ractx *_ra1e098199Ctx) _ra1e098199CaseBody47() {
	{
		__ractx.t1, __ractx.t2 = sedOp{kind: sedDelete, from: __ractx.v4, to: __ractx.v7}, nil
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case48() bool {
	return __ractx.t14 == 'c'
}
func (__ractx *_ra1e098199Ctx) _ra1e098199CaseBody49() {
	{
		__ractx.t1, __ractx.t2 = sedOp{kind: sedChange, from: __ractx.v4, to: __ractx.v7, text: sedText(__ractx.v10)}, nil
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case50() bool {
	return __ractx.t14 == 'a'
}
func (__ractx *_ra1e098199Ctx) _ra1e098199CaseBody51() {
	{
		__ractx.t1, __ractx.t2 = sedOp{kind: sedAppend, from: __ractx.v4, to: __ractx.v7, text: sedText(__ractx.v10)}, nil
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case52() bool {
	return __ractx.t14 == 'i'
}
func (__ractx *_ra1e098199Ctx) _ra1e098199CaseBody53() {
	{
		__ractx.t1, __ractx.t2 = sedOp{kind: sedInsert, from: __ractx.v4, to: __ractx.v7, text: sedText(__ractx.v10)}, nil
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case54() bool {
	return __ractx.t14 == 's'
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step56() {
	__ractx.v11, __ractx.v12 = parseSubstitution(__ractx.v10)
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond58() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then59() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, __ractx.v12
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If57() {
	if __ractx._ra1e098199Cond58() {
		__ractx._ra1e098199Then59()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step60() {
	__ractx.v11.from, __ractx.v11.to, __ractx.v11.addressed = __ractx.v4, __ractx.v7, true
}
func (__ractx *_ra1e098199Ctx) _ra1e098199CaseBody55() {
	__ractx._ra1e098199Step56()
	__ractx._ra1e098199If57()
	__ractx._ra1e098199Step60()
	{
		__ractx.t1, __ractx.t2 = __ractx.v11, nil
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199SwitchDefault61() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedUnsupported
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case62() {
	if __ractx._ra1e098199Case54() {
		__ractx._ra1e098199CaseBody55()
		return
	} else {
		__ractx._ra1e098199SwitchDefault61()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case63() {
	if __ractx._ra1e098199Case52() {
		__ractx._ra1e098199CaseBody53()
		return
	} else {
		__ractx._ra1e098199Case62()
	}
}
