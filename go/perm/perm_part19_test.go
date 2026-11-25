package perm

func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then15() {
	__ractx._ra488bb6d8Step16()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If13() {
	if __ractx._ra488bb6d8Cond14() {
		__ractx._ra488bb6d8Then15()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond18() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8IfInit19() {
	__ractx.v5 = __ractx.v3.Allows(KindDelegate, Scope{SessionID: "sess-child"})
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step21() {
	__ractx.v0.Fatal("after removing delegate, Allows should not permit delegation")
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then20() {
	__ractx._ra488bb6d8Step21()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If17() {
	__ractx._ra488bb6d8IfInit19()
	if __ractx._ra488bb6d8Cond18() {
		__ractx._ra488bb6d8Then20()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond23() bool {
	return !__ractx.v2.Delegate() || !kindSet(__ractx.v2.Kinds())[KindDelegate]
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step25() {
	__ractx.v0.Fatal("Narrow modified the parent capability's delegate flag")
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then24() {
	__ractx._ra488bb6d8Step25()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If22() {
	if __ractx._ra488bb6d8Cond23() {
		__ractx._ra488bb6d8Then24()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step26() {
	__ractx.v6, __ractx.v4 = __ractx.v2.Narrow("sess-other", true)
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond28() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step30() {
	__ractx.v0.Fatalf("Narrow keeping delegate: %v", __ractx.v4)
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then29() {
	__ractx._ra488bb6d8Step30()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If27() {
	if __ractx._ra488bb6d8Cond28() {
		__ractx._ra488bb6d8Then29()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond32() bool {
	return !__ractx.v6.Delegate() || !kindSet(__ractx.v6.Kinds())[KindDelegate]
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Step34() {
	__ractx.v0.Fatalf("with delegate=true the child capability should keep delegation: %v", __ractx.v6.Kinds())
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Then33() {
	__ractx._ra488bb6d8Step34()
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8If31() {
	if __ractx._ra488bb6d8Cond32() {
		__ractx._ra488bb6d8Then33()
	}
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8Cond36() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra488bb6d8Ctx) _ra488bb6d8IfInit37() {
	__ractx.v7 = __ractx.v6.Allows(KindDelegate, Scope{WorkspaceID: "ws-1",
		PathPrefix: "src", SessionID: "sess-other", ConfigurationID: "cfg-1"})
}
