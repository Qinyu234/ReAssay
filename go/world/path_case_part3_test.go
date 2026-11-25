package world

func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If36() {
	__ractx._ra5ca5afa3IfInit38()
	if __ractx._ra5ca5afa3Cond37() {
		__ractx._ra5ca5afa3Then39()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond42() bool {
	return exactEntry(__ractx.v0, __ractx.v1.Root(), "case")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step44() {
	__ractx.v0.Fatal("a second directory differing only by case was created")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then43() {
	__ractx._ra5ca5afa3Step44()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If41() {
	if __ractx._ra5ca5afa3Cond42() {
		__ractx._ra5ca5afa3Then43()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond46() bool {
	return __ractx.v11 != nil || __ractx.v10 != "original"
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit47() {
	__ractx.v10, __ractx.v11 = __ractx.v1.Read("Case/A.txt")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step49() {
	__ractx.v0.Fatalf("Read(Case/A.txt) = %q, %v", __ractx.v10, __ractx.v11)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then48() {
	__ractx._ra5ca5afa3Step49()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If45() {
	__ractx._ra5ca5afa3IfInit47()
	if __ractx._ra5ca5afa3Cond46() {
		__ractx._ra5ca5afa3Then48()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond51() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit52() {
	__ractx.v12 = __ractx.v1.WriteBytes("Case/B.txt", []byte("b"))
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step54() {
	__ractx.v0.Fatalf("WriteBytes(Case/B.txt): %v", __ractx.v12)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then53() {
	__ractx._ra5ca5afa3Step54()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If50() {
	__ractx._ra5ca5afa3IfInit52()
	if __ractx._ra5ca5afa3Cond51() {
		__ractx._ra5ca5afa3Then53()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond56() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit57() {
	__ractx.v13 = __ractx.v1.CreateDir("Case/Sub")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step59() {
	__ractx.v0.Fatalf("CreateDir(Case/Sub): %v", __ractx.v13)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then58() {
	__ractx._ra5ca5afa3Step59()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If55() {
	__ractx._ra5ca5afa3IfInit57()
	if __ractx._ra5ca5afa3Cond56() {
		__ractx._ra5ca5afa3Then58()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond61() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit62() {
	__ractx.v14 = __ractx.v1.Rename("Case/B.txt", "Case/C.txt")
}
