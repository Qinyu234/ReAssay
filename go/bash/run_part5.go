package bash

import "reassay/world"

func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step66() {
	__ractx.v22, __ractx.v20 = writePair(__ractx.v0, __ractx.v1.path, nil, false)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody54() {
	__ractx._ra4e35c500Step55()
	__ractx._ra4e35c500If56()
	__ractx._ra4e35c500If59()
	__ractx._ra4e35c500If62()
	__ractx._ra4e35c500Step66()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", onePair(__ractx.v22), __ractx.v20
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case67() bool {
	return __ractx.t39 == stepRm
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step69() {
	__ractx.v23, __ractx.v24 = applyPair(__ractx.v0, world.Op{Kind: world.KindRm, Path: __ractx.v1.path})
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody68() {
	__ractx._ra4e35c500Step69()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", onePair(__ractx.v23), __ractx.v24
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case70() bool {
	return __ractx.t39 == stepCp
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond73() bool {
	return __ractx.v25 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500IfInit74() {
	__ractx.v25 = checkRedirectParent(__ractx.v0, __ractx.v1.dst, __ractx.v9)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then75() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v25
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If72() {
	__ractx._ra4e35c500IfInit74()
	if __ractx._ra4e35c500Cond73() {
		__ractx._ra4e35c500Then75()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step76() {
	__ractx.v26, __ractx.v27 = applyPair(__ractx.v0,
		world.Op{Kind: world.KindCp, Src: __ractx.v1.src, Dst: __ractx.v1.dst})
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody71() {
	__ractx._ra4e35c500If72()
	__ractx._ra4e35c500Step76()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", onePair(__ractx.v26), __ractx.v27
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case77() bool {
	return __ractx.t39 == stepMv
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step79() {
	__ractx.v28, __ractx.v29 = applyPair(__ractx.v0,
		world.Op{Kind: world.KindMv, Src: __ractx.v1.src, Dst: __ractx.v1.dst})
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody78() {
	__ractx._ra4e35c500Step79()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", onePair(__ractx.v28), __ractx.v29
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case80() bool {
	return __ractx.t39 == stepRmdir
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step82() {
	__ractx.v30, __ractx.v31 = applyPair(__ractx.v0, world.Op{Kind: world.KindRmdir, Path: __ractx.v1.path})
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody81() {
	__ractx._ra4e35c500Step82()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", onePair(__ractx.v30), __ractx.v31
		panic(_ra4e35c500Return)
	}
}
