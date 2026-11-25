package world

func (__ractx *_ra2079c68Ctx) _ra2079c68Then39() {
	__ractx._ra2079c68Step40()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If37() {
	if __ractx._ra2079c68Cond38() {
		__ractx._ra2079c68Then39()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step41() {
	_, __ractx.v3 = __ractx.v2.UndoN(__ractx.v1, 1)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond43() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step45() {
	__ractx.v0.Fatal("undo unexpectedly succeeded on an effect record")
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then44() {
	__ractx._ra2079c68Step45()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If42() {
	if __ractx._ra2079c68Cond43() {
		__ractx._ra2079c68Then44()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step46() {
	requireIrreversibleEffect(__ractx.v0, __ractx.v3, "head-old",
		"git -C . reset --hard head-old", "no byte-level inverse")
	__ractx.v11, __ractx.v3 = __ractx.v2.Head()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond48() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step50() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then49() {
	__ractx._ra2079c68Step50()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If47() {
	if __ractx._ra2079c68Cond48() {
		__ractx._ra2079c68Then49()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond52() bool {
	return __ractx.v11 != __ractx.v10
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step54() {
	__ractx.v0.Fatalf("a failed undo still appended to the chain: %d -> %d", __ractx.v10, __ractx.v11)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then53() {
	__ractx._ra2079c68Step54()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If51() {
	if __ractx._ra2079c68Cond52() {
		__ractx._ra2079c68Then53()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond56() bool {
	return __ractx.v12
}
func (__ractx *_ra2079c68Ctx) _ra2079c68IfInit57() {
	__ractx.v12, _ = __ractx.v1.ExistsFile("a.txt")
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step59() {
	__ractx.v0.Fatal("undoing the effect record changed the world: a.txt reappeared")
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then58() {
	__ractx._ra2079c68Step59()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If55() {
	__ractx._ra2079c68IfInit57()
	if __ractx._ra2079c68Cond56() {
		__ractx._ra2079c68Then58()
	}
}
