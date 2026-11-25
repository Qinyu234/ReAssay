package configuration

import "time"

func (__ractx *_ra171f944bCtx) _ra171f944bStep13() {
	normalizeRevision(&__ractx.v4)
}
func (__ractx *_ra171f944bCtx) _ra171f944bCond15() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra171f944bCtx) _ra171f944bIfInit16() {
	__ractx.v11 = validateRevision(&__ractx.v4)
}
func (__ractx *_ra171f944bCtx) _ra171f944bThen17() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = Configuration{}, Revision{}, __ractx.v11
		panic(_ra171f944bReturn)
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bIf14() {
	__ractx._ra171f944bIfInit16()
	if __ractx._ra171f944bCond15() {
		__ractx._ra171f944bThen17()
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bStep18() {
	__ractx.v12 = time.Now().UnixMilli()
	__ractx.v13 = __ractx.v8.LatestRevision + 1
	__ractx.v4.Revision = __ractx.v13
	__ractx.v4.CreatedAt = __ractx.v12
}
func (__ractx *_ra171f944bCtx) _ra171f944bStep19() {
	__ractx.v14 = &configurationRecord{Configuration: Configuration{ID: __ractx.v8.ID,
		Name: __ractx.v3, LatestRevision: __ractx.v13,
		CreatedAt: __ractx.v8.CreatedAt, UpdatedAt: __ractx.v12}, Revisions: make([]Revision, 0, len(__ractx.v8.Revisions)+1)}
}
func (__ractx *_ra171f944bCtx) _ra171f944bRangeValue21() {
	__ractx.t18 = __ractx.v8.Revisions
}
func (__ractx *_ra171f944bCtx) _ra171f944bStep23() {
	__ractx.v14.Revisions = append(__ractx.v14.Revisions, cloneRevision(__ractx.v15))
}
func (__ractx *_ra171f944bCtx) _ra171f944bLoop22() {
	__ractx._ra171f944bStep23()
}
func (__ractx *_ra171f944bCtx) _ra171f944bRange20() {
	__ractx._ra171f944bRangeValue21()
	for _, __ractx.v15 = range __ractx.t18 {
		if _ra171f944bRunLoop(1, func() {
			__ractx._ra171f944bLoop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bStep24() {
	__ractx.v14.Revisions = append(__ractx.v14.Revisions, cloneRevision(__ractx.v4))
	__ractx.v0.configurations[__ractx.v1] = __ractx.v14
}
func (__ractx *_ra171f944bCtx) _ra171f944bCond26() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra171f944bCtx) _ra171f944bIfInit27() {
	__ractx.v16 = __ractx.v0.persistLocked()
}
func (__ractx *_ra171f944bCtx) _ra171f944bStep29() {
	__ractx.v0.configurations[__ractx.v1] = __ractx.v8
}
func (__ractx *_ra171f944bCtx) _ra171f944bThen28() {
	__ractx._ra171f944bStep29()
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = Configuration{}, Revision{}, __ractx.v16
		panic(_ra171f944bReturn)
	}
}
func (__ractx *_ra171f944bCtx) _ra171f944bIf25() {
	__ractx._ra171f944bIfInit27()
	if __ractx._ra171f944bCond26() {
		__ractx._ra171f944bThen28()
	}
}
