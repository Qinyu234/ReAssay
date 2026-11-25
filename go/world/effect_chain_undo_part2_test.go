package world

func (__ractx *_ra2079c68Ctx) _ra2079c68IfInit18() {
	_, __ractx.v6 = __ractx.v2.UndoN(__ractx.v1, 1)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step20() {
	__ractx.v0.Fatalf("undo the recorded write: %v", __ractx.v6)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then19() {
	__ractx._ra2079c68Step20()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If16() {
	__ractx._ra2079c68IfInit18()
	if __ractx._ra2079c68Cond17() {
		__ractx._ra2079c68Then19()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond22() bool {
	return __ractx.v7
}
func (__ractx *_ra2079c68Ctx) _ra2079c68IfInit23() {
	__ractx.v7, _ = __ractx.v1.ExistsFile("a.txt")
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step25() {
	__ractx.v0.Fatal("the recorded write should have been undone")
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then24() {
	__ractx._ra2079c68Step25()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If21() {
	__ractx._ra2079c68IfInit23()
	if __ractx._ra2079c68Cond22() {
		__ractx._ra2079c68Then24()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step26() {
	__ractx.v8, __ractx.v3 = EffectPair(Effect{Tier: 1,
		Resource: "git", Identity: "head-old", Before: "head-old",
		After: "head-new", Compensation: "git -C . reset --hard head-old"})
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then29() {
	__ractx._ra2079c68Step30()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If27() {
	if __ractx._ra2079c68Cond28() {
		__ractx._ra2079c68Then29()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond32() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68IfInit33() {
	_, __ractx.v9 = __ractx.v2.Append("git commit -m two", []Pair{__ractx.v8})
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step35() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Then34() {
	__ractx._ra2079c68Step35()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68If31() {
	__ractx._ra2079c68IfInit33()
	if __ractx._ra2079c68Cond32() {
		__ractx._ra2079c68Then34()
	}
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step36() {
	__ractx.v10, __ractx.v3 = __ractx.v2.Head()
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Cond38() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2079c68Ctx) _ra2079c68Step40() {
	__ractx.v0.Fatal(__ractx.v3)
}
