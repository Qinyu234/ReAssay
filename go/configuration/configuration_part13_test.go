package configuration_test

import (
	"errors"
	"reassay/configuration"
)

func (__ractx *_ra140a670Ctx) _ra140a670Then58() {
	__ractx._ra140a670Step59()
}
func (__ractx *_ra140a670Ctx) _ra140a670If55() {
	__ractx._ra140a670IfInit57()
	if __ractx._ra140a670Cond56() {
		__ractx._ra140a670Then58()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond61() bool {
	return !errors.Is(__ractx.v12, configuration.ErrConflict)
}
func (__ractx *_ra140a670Ctx) _ra140a670IfInit62() {
	_, _, __ractx.v12 = __ractx.v1.Publish(__ractx.v2.ID, 1, "Stale", fullRevision())
}
func (__ractx *_ra140a670Ctx) _ra140a670Step64() {
	__ractx.v0.Fatalf("stale Publish error = %v, want ErrConflict", __ractx.v12)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then63() {
	__ractx._ra140a670Step64()
}
func (__ractx *_ra140a670Ctx) _ra140a670If60() {
	__ractx._ra140a670IfInit62()
	if __ractx._ra140a670Cond61() {
		__ractx._ra140a670Then63()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Step65() {
	__ractx.v13, __ractx.v14, __ractx.v4 = __ractx.v1.Get(__ractx.v2.ID)
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond67() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra140a670Ctx) _ra140a670Step69() {
	__ractx.v0.Fatalf("Get after conflict: %v", __ractx.v4)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then68() {
	__ractx._ra140a670Step69()
}
func (__ractx *_ra140a670Ctx) _ra140a670If66() {
	if __ractx._ra140a670Cond67() {
		__ractx._ra140a670Then68()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond71() bool {
	return _raAny(func() bool {
		return __ractx.v13.LatestRevision != 2
	}, func() bool {
		return __ractx.v14.Revision != 2
	}, func() bool {
		return __ractx.v13.Name != "Published"
	})
}
func (__ractx *_ra140a670Ctx) _ra140a670Step73() {
	__ractx.v0.Fatalf("stale Publish changed state: %+v / %+v", __ractx.v13, __ractx.v14)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then72() {
	__ractx._ra140a670Step73()
}
func (__ractx *_ra140a670Ctx) _ra140a670If70() {
	if __ractx._ra140a670Cond71() {
		__ractx._ra140a670Then72()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond75() bool {
	return !errors.Is(__ractx.v15, configuration.ErrNotFound)
}
func (__ractx *_ra140a670Ctx) _ra140a670IfInit76() {
	_, _, __ractx.v15 = __ractx.v1.Publish("configuration_missing", 1, "Missing", configuration.Revision{})
}
func (__ractx *_ra140a670Ctx) _ra140a670Step78() {
	__ractx.v0.Fatalf("Publish missing error = %v, want ErrNotFound", __ractx.v15)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then77() {
	__ractx._ra140a670Step78()
}
func (__ractx *_ra140a670Ctx) _ra140a670If74() {
	__ractx._ra140a670IfInit76()
	if __ractx._ra140a670Cond75() {
		__ractx._ra140a670Then77()
	}
}
