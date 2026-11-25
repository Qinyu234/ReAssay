package world

func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond17() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step19() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then18() {
	__ractx._ra2f6bd25Step19()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If16() {
	if __ractx._ra2f6bd25Cond17() {
		__ractx._ra2f6bd25Then18()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step20() {
	__ractx.v6 = "{\"seq\":1,\"at\":\"2026-11-21T04:00:00Z\",\"cmd\":\"echo hi\",\"pairs\"" +
		":null,\"group\":\"g1\",\"stage\":1}"
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond22() bool {
	return string(__ractx.v5) != __ractx.v6
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step24() {
	__ractx.v0.Fatalf("digest input for empty call changed:\n got %s\nwant %s", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then23() {
	__ractx._ra2f6bd25Step24()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If21() {
	if __ractx._ra2f6bd25Cond22() {
		__ractx._ra2f6bd25Then23()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step25() {
	__ractx.v7 = tempWorld(__ractx.v0)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step26() {
	__ractx.v8, __ractx.v3 = OpenChain(__ractx.v7.State())
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then29() {
	__ractx._ra2f6bd25Step30()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If27() {
	if __ractx._ra2f6bd25Cond28() {
		__ractx._ra2f6bd25Then29()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond32() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25IfInit33() {
	_, __ractx.v9 = __ractx.v8.Append("echo hi > a.txt", nil)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step35() {
	__ractx.v0.Fatalf("append: %v", __ractx.v9)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then34() {
	__ractx._ra2f6bd25Step35()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If31() {
	__ractx._ra2f6bd25IfInit33()
	if __ractx._ra2f6bd25Cond32() {
		__ractx._ra2f6bd25Then34()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step36() {
	__ractx.v10 = chainRawLines(__ractx.v0, __ractx.v8)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond38() bool {
	return len(__ractx.v10) != 1
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step40() {
	__ractx.v0.Fatalf("chain line count = %d, want 1", len(__ractx.v10))
}
