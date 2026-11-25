package bash

func (__ractx *_ra4e35c500Ctx) _ra4e35c500If24() {
	if __ractx._ra4e35c500Cond25() {
		__ractx._ra4e35c500Then26()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step27() {
	__ractx.v17, __ractx.v18 = mountStep(__ractx.v3, __ractx.v1, __ractx.v2, __ractx.v8, __ractx.v9)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond29() bool {
	return __ractx.v18 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then30() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v18
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If28() {
	if __ractx._ra4e35c500Cond29() {
		__ractx._ra4e35c500Then30()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step31() {
	__ractx.v1 = __ractx.v17
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case33() bool {
	return __ractx.t39 == stepEcho
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody34() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = string(__ractx.v1.text), nil, nil
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case35() bool {
	return __ractx.t39 == stepCat
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody36() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = catStep(__ractx.v0, __ractx.v1.paths)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case37() bool {
	return __ractx.t39 == stepLs
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody38() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = lsStep(__ractx.v0, __ractx.v1.path)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case39() bool {
	return __ractx.t39 == stepGrep
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody40() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = grepStep(__ractx.v0, __ractx.v1.needle, __ractx.v1.glob, __ractx.v1.grep)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case41() bool {
	return __ractx.t39 == stepHead
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody42() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = headTailStep(__ractx.v0, __ractx.v1.path, __ractx.v1.lines, __ractx.v1.tail)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case43() bool {
	return __ractx.t39 == stepWc
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody44() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = wcStep(__ractx.v0, __ractx.v1.path, __ractx.v1.wc)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case45() bool {
	return __ractx.t39 == stepFind
}
