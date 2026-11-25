package store

func (__ractx *_ra36d3902Ctx) _ra36d3902Then5() {
	{
		__ractx.t9, __ractx.t10 = nil, __ractx.v13
		panic(_ra36d3902Return)
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If3() {
	if __ractx._ra36d3902Cond4() {
		__ractx._ra36d3902Then5()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step6() {
	__ractx.v14 = false
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond8() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond11() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra36d3902Ctx) _ra36d3902IfInit12() {
	__ractx.v15 = __ractx.v8(__ractx.v11, __ractx.v12)
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then13() {
	{
		__ractx.t9, __ractx.t10 = nil, __ractx.v15
		panic(_ra36d3902Return)
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If10() {
	__ractx._ra36d3902IfInit12()
	if __ractx._ra36d3902Cond11() {
		__ractx._ra36d3902Then13()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then9() {
	__ractx._ra36d3902If10()
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If7() {
	if __ractx._ra36d3902Cond8() {
		__ractx._ra36d3902Then9()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step14() {
	__ractx.v16 = *__ractx.v7
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond16() bool {
	return __ractx.v16.root == ""
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step18() {
	__ractx.v16.root = __ractx.v5
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then17() {
	__ractx._ra36d3902Step18()
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If15() {
	if __ractx._ra36d3902Cond16() {
		__ractx._ra36d3902Then17()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Cond20() bool {
	return __ractx.v16.kind == ""
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step22() {
	__ractx.v16.kind = "root"
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Then21() {
	__ractx._ra36d3902Step22()
}
func (__ractx *_ra36d3902Ctx) _ra36d3902If19() {
	if __ractx._ra36d3902Cond20() {
		__ractx._ra36d3902Then21()
	}
}
func (__ractx *_ra36d3902Ctx) _ra36d3902Step23() {
	__ractx.v17 = &Session{Header: Header{Type: "session",
		Version: version, ID: __ractx.v5, Project: __ractx.v1,
		Cwd: __ractx.v2, Provider: __ractx.v3, Model: __ractx.v4,
		CreatedAt: __ractx.v6, Parent: __ractx.v16.parent,
		Root: __ractx.v16.root, Depth: __ractx.v16.depth, Kind: __ractx.v16.kind}, store: __ractx.v0}
}
