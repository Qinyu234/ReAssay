package bash

import "reassay/world"

func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case83() bool {
	return __ractx.t39 == stepMkdir
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond86() bool {
	return !__ractx.v1.parents
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step88() {
	__ractx.v32, __ractx.v33 = applyPair(__ractx.v0, world.Op{Kind: world.KindMkdir, Path: __ractx.v1.path})
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then87() {
	__ractx._ra4e35c500Step88()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", onePair(__ractx.v32), __ractx.v33
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If85() {
	if __ractx._ra4e35c500Cond86() {
		__ractx._ra4e35c500Then87()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step89() {
	__ractx.v34, __ractx.v35 = mkdirPairs(__ractx.v0, __ractx.v1.path)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody84() {
	__ractx._ra4e35c500If85()
	__ractx._ra4e35c500Step89()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", __ractx.v34, __ractx.v35
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case90() bool {
	return __ractx.t39 == stepSed
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step92() {
	__ractx.v36, __ractx.v37 = sedPairs(__ractx.v0, __ractx.v1.path, __ractx.v1.scripts)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500CaseBody91() {
	__ractx._ra4e35c500Step92()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", __ractx.v36, __ractx.v37
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500SwitchEnd93() {
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case94() {
	if __ractx._ra4e35c500Case90() {
		__ractx._ra4e35c500CaseBody91()
		return
	} else {
		__ractx._ra4e35c500SwitchEnd93()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case95() {
	if __ractx._ra4e35c500Case83() {
		__ractx._ra4e35c500CaseBody84()
		return
	} else {
		__ractx._ra4e35c500Case94()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case96() {
	if __ractx._ra4e35c500Case80() {
		__ractx._ra4e35c500CaseBody81()
		return
	} else {
		__ractx._ra4e35c500Case95()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case97() {
	if __ractx._ra4e35c500Case77() {
		__ractx._ra4e35c500CaseBody78()
		return
	} else {
		__ractx._ra4e35c500Case96()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Case98() {
	if __ractx._ra4e35c500Case70() {
		__ractx._ra4e35c500CaseBody71()
		return
	} else {
		__ractx._ra4e35c500Case97()
	}
}
