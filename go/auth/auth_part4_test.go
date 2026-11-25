package auth

func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If32() {
	__ractx._ra19bd1c99IfInit34()
	if __ractx._ra19bd1c99Cond33() {
		__ractx._ra19bd1c99Then35()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step37() {
	__ractx.v13 = mustGrant(__ractx.v0, Options{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1})
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step38() {
	__ractx.v14 = mustAttenuate(__ractx.v0, __ractx.v13,
		mustGrant(__ractx.v0, Options{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: 10}))
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step39() {
	__ractx.v15 = mustAttenuate(__ractx.v0, __ractx.v14,
		mustGrant(__ractx.v0, Options{Read: []string{"**"}, MaxBytes: 1, MaxAtoms: 1}))
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond41() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit42() {
	__ractx.v16 = __ractx.v15.Within(__ractx.v13)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step44() {
	__ractx.v0.Fatalf("transitivity failed: tiny ⊆ unlimited, got: %v", __ractx.v16)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then43() {
	__ractx._ra19bd1c99Step44()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If40() {
	__ractx._ra19bd1c99IfInit42()
	if __ractx._ra19bd1c99Cond41() {
		__ractx._ra19bd1c99Then43()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step45() {
	__ractx.v17 = Rights{read: []string{"**"}, maxBytes: 1}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step46() {
	__ractx.v18 = Rights{read: []string{"src/**"}}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond48() bool {
	return __ractx.v19 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit49() {
	__ractx.v19 = __ractx.v18.Within(__ractx.v17)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step51() {
	__ractx.v0.Fatalf("narrow ⊆ wide: %v", __ractx.v19)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then50() {
	__ractx._ra19bd1c99Step51()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If47() {
	__ractx._ra19bd1c99IfInit49()
	if __ractx._ra19bd1c99Cond48() {
		__ractx._ra19bd1c99Then50()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond53() bool {
	return __ractx.v20 == nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit54() {
	__ractx.v20 = __ractx.v17.Within(__ractx.v18)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step56() {
	__ractx.v0.Fatal("wide ⊆ narrow must not hold")
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then55() {
	__ractx._ra19bd1c99Step56()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If52() {
	__ractx._ra19bd1c99IfInit54()
	if __ractx._ra19bd1c99Cond53() {
		__ractx._ra19bd1c99Then55()
	}
}
