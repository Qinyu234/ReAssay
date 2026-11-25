package configuration_test

import (
	"reassay/configuration"
	"reflect"
	"time"
)

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen27() {
	__ractx._ra6c3ca0cdStep28()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf25() {
	if __ractx._ra6c3ca0cdCond26() {
		__ractx._ra6c3ca0cdThen27()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond30() bool {
	return !reflect.DeepEqual(__ractx.v5, withRevisionIdentity(fullRevision(), 1, __ractx.v4.CreatedAt))
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep32() {
	__ractx.v0.Fatalf("first revision = %#v", __ractx.v5)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen31() {
	__ractx._ra6c3ca0cdStep32()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf29() {
	if __ractx._ra6c3ca0cdCond30() {
		__ractx._ra6c3ca0cdThen31()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep33() {
	time.Sleep(2 * time.Millisecond)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep34() {
	__ractx.v7, _, __ractx.v6 = __ractx.v3.Create("Beta", configuration.Revision{})
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond36() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep38() {
	__ractx.v0.Fatalf("Create Beta: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen37() {
	__ractx._ra6c3ca0cdStep38()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf35() {
	if __ractx._ra6c3ca0cdCond36() {
		__ractx._ra6c3ca0cdThen37()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond40() bool {
	return __ractx.v7.CreatedAt < __ractx.v4.CreatedAt
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep42() {
	__ractx.v0.Fatalf("createdAt went backwards: %d then %d", __ractx.v4.CreatedAt, __ractx.v7.CreatedAt)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen41() {
	__ractx._ra6c3ca0cdStep42()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf39() {
	if __ractx._ra6c3ca0cdCond40() {
		__ractx._ra6c3ca0cdThen41()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep43() {
	__ractx.v8, __ractx.v6 = __ractx.v3.List()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond45() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep47() {
	__ractx.v0.Fatalf("List: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen46() {
	__ractx._ra6c3ca0cdStep47()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf44() {
	if __ractx._ra6c3ca0cdCond45() {
		__ractx._ra6c3ca0cdThen46()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond49() bool {
	return _raAny(func() bool {
		return len(__ractx.v8) != 2
	}, func() bool {
		return __ractx.v8[0].ID != __ractx.v4.ID
	}, func() bool {
		return __ractx.v8[1].ID != __ractx.v7.ID
	})
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep51() {
	__ractx.v0.Fatalf("list = %+v", __ractx.v8)
}
