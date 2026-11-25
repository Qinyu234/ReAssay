package store

func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step31() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then30() {
	__ractx._ra1e0d99a6Step31()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If27() {
	__ractx._ra1e0d99a6IfInit29()
	if __ractx._ra1e0d99a6Cond28() {
		__ractx._ra1e0d99a6Then30()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond33() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6IfInit34() {
	__ractx.v9 = __ractx.v5.Append(Event{Role: "user", Content: "subtask question"})
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step36() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then35() {
	__ractx._ra1e0d99a6Step36()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If32() {
	__ractx._ra1e0d99a6IfInit34()
	if __ractx._ra1e0d99a6Cond33() {
		__ractx._ra1e0d99a6Then35()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step37() {
	__ractx.v10, __ractx.v3 = __ractx.v1.Children(__ractx.v2.ID())
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond39() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step41() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then40() {
	__ractx._ra1e0d99a6Step41()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If38() {
	if __ractx._ra1e0d99a6Cond39() {
		__ractx._ra1e0d99a6Then40()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond43() bool {
	return len(__ractx.v10) != 3
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step45() {
	__ractx.v0.Fatalf("Children returned %d sessions, want 3", len(__ractx.v10))
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then44() {
	__ractx._ra1e0d99a6Step45()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If42() {
	if __ractx._ra1e0d99a6Cond43() {
		__ractx._ra1e0d99a6Then44()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step46() {
	__ractx.v11 = []string{__ractx.v5.ID(), __ractx.v6.ID(), __ractx.v7.ID()}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6RangeValue48() {
	__ractx.t18 = __ractx.v10
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond51() bool {
	return __ractx.v13.ID() != __ractx.v11[__ractx.v12]
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step53() {
	__ractx.v0.Fatalf("child %d is %s, want %s (should follow creation order)",
		__ractx.v12, __ractx.v13.ID(), __ractx.v11[__ractx.v12])
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then52() {
	__ractx._ra1e0d99a6Step53()
}
