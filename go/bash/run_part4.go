package bash

func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody46() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = findStep(__ractx.v0, __ractx.v1.path, __ractx.v1.glob)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case47() bool {
	return __ractx.t39 == stepDiff
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody48() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = diffStep(__ractx.v0, __ractx.v1.src, __ractx.v1.dst)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case49() bool {
	return __ractx.t39 == stepPwd
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody50() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = __ractx.v2+"\n", nil, nil
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case51() bool {
	return __ractx.t39 == stepPipe
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody52() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = pipeStep(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v3)
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case53() bool {
	return __ractx.t39 == stepTouch
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step55() {
	__ractx.v19, __ractx.v20 = __ractx.v0.ExistsFile(__ractx.v1.path)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond57() bool {
	return __ractx.v20 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then58() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v20
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If56() {
	if __ractx._ra4e35c500Cond57() {
		__ractx._ra4e35c500Then58()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond60() bool {
	return __ractx.v19
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then61() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, nil
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If59() {
	if __ractx._ra4e35c500Cond60() {
		__ractx._ra4e35c500Then61()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond63() bool {
	return __ractx.v21 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500IfInit64() {
	__ractx.v21 = checkRedirectParent(__ractx.v0, __ractx.v1.path, __ractx.v8)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then65() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v21
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If62() {
	__ractx._ra4e35c500IfInit64()
	if __ractx._ra4e35c500Cond63() {
		__ractx._ra4e35c500Then65()
	}
}
