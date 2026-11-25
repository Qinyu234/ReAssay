package configuration

import "fmt"

func (__ractx *_rad6270603Ctx) _rad6270603Cond17() bool {
	return __ractx.v8
}
func (__ractx *_rad6270603Ctx) _rad6270603IfInit18() {
	_, __ractx.v8 = __ractx.v3[__ractx.v7.ID]
}
func (__ractx *_rad6270603Ctx) _rad6270603Then19() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: corrupt store: duplicate configuration id %s", __ractx.v7.ID)
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If16() {
	__ractx._rad6270603IfInit18()
	if __ractx._rad6270603Cond17() {
		__ractx._rad6270603Then19()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond21() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rad6270603Ctx) _rad6270603IfInit22() {
	__ractx.v9 = validateName(__ractx.v7.Name)
}
func (__ractx *_rad6270603Ctx) _rad6270603Then23() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: corrupt store: %w", __ractx.v9)
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If20() {
	__ractx._rad6270603IfInit22()
	if __ractx._rad6270603Cond21() {
		__ractx._rad6270603Then23()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond25() bool {
	return __ractx.v7.LatestRevision <= 0 || int64(len(__ractx.v7.Revisions)) != __ractx.v7.LatestRevision
}
func (__ractx *_rad6270603Ctx) _rad6270603Then26() {
	{
		__ractx.t1, __ractx.t2 = nil,
			fmt.Errorf("configuration: corrupt store: revision count mismatch for %s", __ractx.v7.ID)
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If24() {
	if __ractx._rad6270603Cond25() {
		__ractx._rad6270603Then26()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Step27() {
	__ractx.v10 = make([]Revision, len(__ractx.v7.Revisions))
}
func (__ractx *_rad6270603Ctx) _rad6270603RangeValue29() {
	__ractx.t17 = __ractx.v7.Revisions
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond32() bool {
	return __ractx.v12.Revision != int64(__ractx.v11+1)
}
func (__ractx *_rad6270603Ctx) _rad6270603Then33() {
	{
		__ractx.t1, __ractx.t2 = nil,
			fmt.Errorf("configuration: corrupt store: invalid revision sequence for %s", __ractx.v7.ID)
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If31() {
	if __ractx._rad6270603Cond32() {
		__ractx._rad6270603Then33()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Step34() {
	normalizeRevision(&__ractx.v12)
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond36() bool {
	return __ractx.v13 != nil
}
func (__ractx *_rad6270603Ctx) _rad6270603IfInit37() {
	__ractx.v13 = validateRevision(&__ractx.v12)
}
