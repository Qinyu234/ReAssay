package configuration_test

import "reflect"

func (__ractx *_ra140a670Ctx) _ra140a670Step15() {
	__ractx.v0.Fatalf("Publish: %v", __ractx.v4)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then14() {
	__ractx._ra140a670Step15()
}
func (__ractx *_ra140a670Ctx) _ra140a670If12() {
	if __ractx._ra140a670Cond13() {
		__ractx._ra140a670Then14()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond17() bool {
	return __ractx.v6.LatestRevision != 2 || __ractx.v7.Revision != 2
}
func (__ractx *_ra140a670Ctx) _ra140a670Step19() {
	__ractx.v0.Fatalf("published = %+v revision = %+v", __ractx.v6, __ractx.v7)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then18() {
	__ractx._ra140a670Step19()
}
func (__ractx *_ra140a670Ctx) _ra140a670If16() {
	if __ractx._ra140a670Cond17() {
		__ractx._ra140a670Then18()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond21() bool {
	return __ractx.v6.Name != "Published" || __ractx.v6.CreatedAt != __ractx.v2.CreatedAt
}
func (__ractx *_ra140a670Ctx) _ra140a670Step23() {
	__ractx.v0.Fatalf("published metadata = %+v", __ractx.v6)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then22() {
	__ractx._ra140a670Step23()
}
func (__ractx *_ra140a670Ctx) _ra140a670If20() {
	if __ractx._ra140a670Cond21() {
		__ractx._ra140a670Then22()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond25() bool {
	return _raAny(func() bool {
		return __ractx.v7.Model != "gpt-y"
	}, func() bool {
		return len(__ractx.v7.Instructions) !=
			1
	}, func() bool {
		return __ractx.v7.Instructions[0] != "instruction_c"
	})
}
func (__ractx *_ra140a670Ctx) _ra140a670Step27() {
	__ractx.v0.Fatalf("latest revision = %+v", __ractx.v7)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then26() {
	__ractx._ra140a670Step27()
}
func (__ractx *_ra140a670Ctx) _ra140a670If24() {
	if __ractx._ra140a670Cond25() {
		__ractx._ra140a670Then26()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Step28() {
	__ractx.v8, __ractx.v4 = __ractx.v1.Revision(__ractx.v2.ID, 1)
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond30() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra140a670Ctx) _ra140a670Step32() {
	__ractx.v0.Fatalf("Revision 1: %v", __ractx.v4)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then31() {
	__ractx._ra140a670Step32()
}
func (__ractx *_ra140a670Ctx) _ra140a670If29() {
	if __ractx._ra140a670Cond30() {
		__ractx._ra140a670Then31()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond34() bool {
	return !reflect.DeepEqual(__ractx.v8, __ractx.v3)
}
func (__ractx *_ra140a670Ctx) _ra140a670Step36() {
	__ractx.v0.Fatalf("revision 1 changed from %#v to %#v", __ractx.v3, __ractx.v8)
}
