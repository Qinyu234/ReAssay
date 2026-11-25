package main

func (__ractx *_rae742950bCtx) _rae742950bCond16() bool {
	return __ractx.v2.Project != "ReAssay"
}
func (__ractx *_rae742950bCtx) _rae742950bStep18() {
	__ractx.v0.Fatalf("default project = %q, want ReAssay", __ractx.v2.Project)
}
func (__ractx *_rae742950bCtx) _rae742950bThen17() {
	__ractx._rae742950bStep18()
}
func (__ractx *_rae742950bCtx) _rae742950bIf15() {
	if __ractx._rae742950bCond16() {
		__ractx._rae742950bThen17()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bStep19() {
	__ractx.v4 = defaultOwner()
}
func (__ractx *_rae742950bCtx) _rae742950bCond21() bool {
	return !validMountName(__ractx.v4)
}
func (__ractx *_rae742950bCtx) _rae742950bStep23() {
	__ractx.v0.Fatalf("default owner = %q", __ractx.v4)
}
func (__ractx *_rae742950bCtx) _rae742950bThen22() {
	__ractx._rae742950bStep23()
}
func (__ractx *_rae742950bCtx) _rae742950bIf20() {
	if __ractx._rae742950bCond21() {
		__ractx._rae742950bThen22()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bStep24() {
	__ractx.v5 = []struct {
		owner, project string
		want           string
	}{{"alice", "..", "-project"}, {"alice", "a/b", "-project"},
		{"alice", "café", "-project"}, {"../alice", "proj", "-owner"}, {"", "proj", ""}}
}
func (__ractx *_rae742950bCtx) _rae742950bRangeValue26() {
	__ractx.t9 = __ractx.v5
}
func (__ractx *_rae742950bCtx) _rae742950bStep28() {
	_, __ractx.v7 = resolveMount(__ractx.v6.owner, __ractx.v6.project, __ractx.v1)
}
func (__ractx *_rae742950bCtx) _rae742950bCond30() bool {
	return __ractx.v6.want == ""
}
func (__ractx *_rae742950bCtx) _rae742950bCond33() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rae742950bCtx) _rae742950bStep35() {
	__ractx.v0.Errorf("resolveMount(%q, %q) = %v, want the default owner",
		__ractx.v6.owner, __ractx.v6.project, __ractx.v7)
}
func (__ractx *_rae742950bCtx) _rae742950bThen34() {
	__ractx._rae742950bStep35()
}
func (__ractx *_rae742950bCtx) _rae742950bIf32() {
	if __ractx._rae742950bCond33() {
		__ractx._rae742950bThen34()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bThen31() {
	__ractx._rae742950bIf32()
	panic(_rae742950bLoop{id: 1, breakLoop: false})
}
func (__ractx *_rae742950bCtx) _rae742950bIf29() {
	if __ractx._rae742950bCond30() {
		__ractx._rae742950bThen31()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bCond37() bool {
	return __ractx.v7 == nil
}
func (__ractx *_rae742950bCtx) _rae742950bStep39() {
	__ractx.v0.Errorf("resolveMount(%q, %q) was accepted", __ractx.v6.owner, __ractx.v6.project)
}
