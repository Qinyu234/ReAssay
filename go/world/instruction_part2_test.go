package world

import "reflect"

func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step19() {
	__ractx.v0.Fatalf("inverse: %v", __ractx.v8)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then18() {
	__ractx._ra74d0fe9Step19()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If16() {
	if __ractx._ra74d0fe9Cond17() {
		__ractx._ra74d0fe9Then18()
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond21() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9IfInit22() {
	__ractx.v10 = __ractx.v1.Apply(__ractx.v3)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step24() {
	__ractx.v0.Fatalf("apply: %v", __ractx.v10)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then23() {
	__ractx._ra74d0fe9Step24()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If20() {
	__ractx._ra74d0fe9IfInit22()
	if __ractx._ra74d0fe9Cond21() {
		__ractx._ra74d0fe9Then23()
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond26() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9IfInit27() {
	__ractx.v11 = __ractx.v9.Apply(__ractx.v3)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step29() {
	__ractx.v0.Fatalf("apply inverse: %v", __ractx.v11)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then28() {
	__ractx._ra74d0fe9Step29()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If25() {
	__ractx._ra74d0fe9IfInit27()
	if __ractx._ra74d0fe9Cond26() {
		__ractx._ra74d0fe9Then28()
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step30() {
	__ractx.v12, __ractx.v8 = __ractx.v3.snapshot()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond32() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step34() {
	__ractx.v0.Fatalf("snapshot: %v", __ractx.v8)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then33() {
	__ractx._ra74d0fe9Step34()
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9If31() {
	if __ractx._ra74d0fe9Cond32() {
		__ractx._ra74d0fe9Then33()
	}
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Cond36() bool {
	return !reflect.DeepEqual(__ractx.v7, __ractx.v12)
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Step38() {
	__ractx.v0.Fatalf("round trip changed the world:\nbefore %v\nafter  %v", keys(__ractx.v7), keys(__ractx.v12))
}
func (__ractx *_ra74d0fe9Ctx) _ra74d0fe9Then37() {
	__ractx._ra74d0fe9Step38()
}
