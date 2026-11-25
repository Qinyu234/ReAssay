package configuration_test

import (
	"errors"
	"reassay/configuration"
)

func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step2() {
	__ractx.v2, _, __ractx.v3 = __ractx.v1.Create("Draft", fullRevision())
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step6() {
	__ractx.v0.Fatalf("Create: %v", __ractx.v3)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Then5() {
	__ractx._raeaca8f48Step6()
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48If3() {
	if __ractx._raeaca8f48Cond4() {
		__ractx._raeaca8f48Then5()
	}
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Cond8() bool {
	return !errors.Is(__ractx.v4, configuration.ErrInvalid)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48IfInit9() {
	_, _, __ractx.v4 = __ractx.v1.Publish(__ractx.v2.ID, 1, "", fullRevision())
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step11() {
	__ractx.v0.Fatalf("Publish empty name error = %v, want ErrInvalid", __ractx.v4)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Then10() {
	__ractx._raeaca8f48Step11()
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48If7() {
	__ractx._raeaca8f48IfInit9()
	if __ractx._raeaca8f48Cond8() {
		__ractx._raeaca8f48Then10()
	}
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step12() {
	__ractx.v5 = fullRevision()
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step13() {
	__ractx.v5.Params.Temperature = 3
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Cond15() bool {
	return !errors.Is(__ractx.v6, configuration.ErrInvalid)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48IfInit16() {
	_, _, __ractx.v6 = __ractx.v1.Publish(__ractx.v2.ID, 1, "Bad", __ractx.v5)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step18() {
	__ractx.v0.Fatalf("Publish invalid content error = %v, want ErrInvalid", __ractx.v6)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Then17() {
	__ractx._raeaca8f48Step18()
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48If14() {
	__ractx._raeaca8f48IfInit16()
	if __ractx._raeaca8f48Cond15() {
		__ractx._raeaca8f48Then17()
	}
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step19() {
	__ractx.v7, __ractx.v8, __ractx.v3 = __ractx.v1.Get(__ractx.v2.ID)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Cond21() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step23() {
	__ractx.v0.Fatalf("Get: %v", __ractx.v3)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Then22() {
	__ractx._raeaca8f48Step23()
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48If20() {
	if __ractx._raeaca8f48Cond21() {
		__ractx._raeaca8f48Then22()
	}
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Cond25() bool {
	return _raAny(func() bool {
		return __ractx.v7.LatestRevision != 1
	}, func() bool {
		return __ractx.v8.Revision != 1
	}, func() bool {
		return __ractx.v7.Name != "Draft"
	})
}
