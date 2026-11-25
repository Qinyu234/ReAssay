package configuration_test

import (
	"errors"
	"reassay/configuration"
	"reflect"
)

func (__ractx *_ra140a670Ctx) _ra140a670Then35() {
	__ractx._ra140a670Step36()
}
func (__ractx *_ra140a670Ctx) _ra140a670If33() {
	if __ractx._ra140a670Cond34() {
		__ractx._ra140a670Then35()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Step37() {
	__ractx.v9, __ractx.v4 = __ractx.v1.Revision(__ractx.v2.ID, 1)
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond39() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra140a670Ctx) _ra140a670Step41() {
	__ractx.v0.Fatalf("Revision 1 again: %v", __ractx.v4)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then40() {
	__ractx._ra140a670Step41()
}
func (__ractx *_ra140a670Ctx) _ra140a670If38() {
	if __ractx._ra140a670Cond39() {
		__ractx._ra140a670Then40()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond43() bool {
	return !reflect.DeepEqual(__ractx.v9, __ractx.v3)
}
func (__ractx *_ra140a670Ctx) _ra140a670Step45() {
	__ractx.v0.Fatalf("revision 1 no longer immutable: %#v", __ractx.v9)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then44() {
	__ractx._ra140a670Step45()
}
func (__ractx *_ra140a670Ctx) _ra140a670If42() {
	if __ractx._ra140a670Cond43() {
		__ractx._ra140a670Then44()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Step46() {
	__ractx.v10, __ractx.v4 = __ractx.v1.Revisions(__ractx.v2.ID)
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond48() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra140a670Ctx) _ra140a670Step50() {
	__ractx.v0.Fatalf("Revisions: %v", __ractx.v4)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then49() {
	__ractx._ra140a670Step50()
}
func (__ractx *_ra140a670Ctx) _ra140a670If47() {
	if __ractx._ra140a670Cond48() {
		__ractx._ra140a670Then49()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond52() bool {
	return _raAny(func() bool {
		return len(__ractx.v10) != 2
	}, func() bool {
		return __ractx.v10[0].Revision != 2
	}, func() bool {
		return __ractx.v10[1].Revision != 1
	})
}
func (__ractx *_ra140a670Ctx) _ra140a670Step54() {
	__ractx.v0.Fatalf("revision history = %+v", __ractx.v10)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then53() {
	__ractx._ra140a670Step54()
}
func (__ractx *_ra140a670Ctx) _ra140a670If51() {
	if __ractx._ra140a670Cond52() {
		__ractx._ra140a670Then53()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond56() bool {
	return !errors.Is(__ractx.v11, configuration.ErrNotFound)
}
func (__ractx *_ra140a670Ctx) _ra140a670IfInit57() {
	_, __ractx.v11 = __ractx.v1.Revision(__ractx.v2.ID, 99)
}
func (__ractx *_ra140a670Ctx) _ra140a670Step59() {
	__ractx.v0.Fatalf("Revision 99 error = %v, want ErrNotFound", __ractx.v11)
}
