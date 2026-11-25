package world

import "reflect"

func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192IfInit19() {
	__ractx.v6 = __ractx.v1.WriteBytes("a.txt", []byte("A"))
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then20() {
	__ractx._ra1a1e5192Step21()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If17() {
	__ractx._ra1a1e5192IfInit19()
	if __ractx._ra1a1e5192Cond18() {
		__ractx._ra1a1e5192Then20()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond23() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192IfInit24() {
	__ractx.v7 = __ractx.v1.WriteBytes("c.txt", []byte("c"))
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step26() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then25() {
	__ractx._ra1a1e5192Step26()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If22() {
	__ractx._ra1a1e5192IfInit24()
	if __ractx._ra1a1e5192Cond23() {
		__ractx._ra1a1e5192Then25()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192IfInit29() {
	__ractx.v8 = __ractx.v1.Hide("b.txt")
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step31() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then30() {
	__ractx._ra1a1e5192Step31()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If27() {
	__ractx._ra1a1e5192IfInit29()
	if __ractx._ra1a1e5192Cond28() {
		__ractx._ra1a1e5192Then30()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step32() {
	__ractx.v9, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond34() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step36() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then35() {
	__ractx._ra1a1e5192Step36()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If33() {
	if __ractx._ra1a1e5192Cond34() {
		__ractx._ra1a1e5192Then35()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step37() {
	__ractx.v10 = Compare(__ractx.v4, __ractx.v9)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond39() bool {
	return !reflect.DeepEqual(__ractx.v10.Added, []string{"c.txt"})
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step41() {
	__ractx.v0.Fatalf("added = %v", __ractx.v10.Added)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then40() {
	__ractx._ra1a1e5192Step41()
}
