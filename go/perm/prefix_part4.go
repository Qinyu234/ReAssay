package perm

func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Cond7() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Then8() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra8e75bc19Return)
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19If6() {
	if __ractx._ra8e75bc19Cond7() {
		__ractx._ra8e75bc19Then8()
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Cond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19IfInit11() {
	__ractx.v4 = idWithin("workspace", __ractx.v0.WorkspaceID, __ractx.v1.WorkspaceID)
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Then12() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra8e75bc19Return)
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19If9() {
	__ractx._ra8e75bc19IfInit11()
	if __ractx._ra8e75bc19Cond10() {
		__ractx._ra8e75bc19Then12()
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19IfInit15() {
	__ractx.v5 = idWithin("session", __ractx.v0.SessionID, __ractx.v1.SessionID)
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Then16() {
	{
		__ractx.t2 = __ractx.v5
		panic(_ra8e75bc19Return)
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19If13() {
	__ractx._ra8e75bc19IfInit15()
	if __ractx._ra8e75bc19Cond14() {
		__ractx._ra8e75bc19Then16()
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19IfInit19() {
	__ractx.v6 = idWithin("configuration", __ractx.v0.ConfigurationID, __ractx.v1.ConfigurationID)
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Then20() {
	{
		__ractx.t2 = __ractx.v6
		panic(_ra8e75bc19Return)
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19If17() {
	__ractx._ra8e75bc19IfInit19()
	if __ractx._ra8e75bc19Cond18() {
		__ractx._ra8e75bc19Then20()
	}
}
func (__ractx *_ra8e75bc19Ctx) execute() {
	__ractx._ra8e75bc19Step1()
	__ractx._ra8e75bc19If2()
	__ractx._ra8e75bc19Step5()
	__ractx._ra8e75bc19If6()
	__ractx._ra8e75bc19If9()
	__ractx._ra8e75bc19If13()
	__ractx._ra8e75bc19If17()
	{
		__ractx.t2 = prefixWithin(__ractx.v0.PathPrefix, __ractx.v1.PathPrefix)
		panic(_ra8e75bc19Return)
	}
}

var _ra8e75bc19Return = &struct{}{}

type _ra8e75bc19Loop struct {
	id        int
	breakLoop bool
}
