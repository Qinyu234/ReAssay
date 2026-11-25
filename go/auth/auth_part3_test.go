package auth

func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond15() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit16() {
	__ractx.v6 = __ractx.v3.Within(__ractx.v1)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step18() {
	__ractx.v0.Fatalf("transitivity failed: atom ⊆ user should hold, got: %v", __ractx.v6)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then17() {
	__ractx._ra19bd1c99Step18()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If14() {
	__ractx._ra19bd1c99IfInit16()
	if __ractx._ra19bd1c99Cond15() {
		__ractx._ra19bd1c99Then17()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step19() {
	__ractx.v7 = Rights{read: []string{"a/b/c"}}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step20() {
	__ractx.v8 = Rights{read: []string{"a/**"}}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step21() {
	__ractx.v9 = Rights{read: []string{"**"}}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond23() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit24() {
	__ractx.v10 = __ractx.v7.Within(__ractx.v8)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step26() {
	__ractx.v0.Fatalf("a ⊆ b: %v", __ractx.v10)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then25() {
	__ractx._ra19bd1c99Step26()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If22() {
	__ractx._ra19bd1c99IfInit24()
	if __ractx._ra19bd1c99Cond23() {
		__ractx._ra19bd1c99Then25()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond28() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit29() {
	__ractx.v11 = __ractx.v8.Within(__ractx.v9)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step31() {
	__ractx.v0.Fatalf("b ⊆ c: %v", __ractx.v11)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then30() {
	__ractx._ra19bd1c99Step31()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If27() {
	__ractx._ra19bd1c99IfInit29()
	if __ractx._ra19bd1c99Cond28() {
		__ractx._ra19bd1c99Then30()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond33() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit34() {
	__ractx.v12 = __ractx.v7.Within(__ractx.v9)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step36() {
	__ractx.v0.Fatalf("transitivity failed: a ⊆ c, got: %v", __ractx.v12)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then35() {
	__ractx._ra19bd1c99Step36()
}
