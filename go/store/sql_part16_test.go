package store

func (__ractx *_ra711bba47Ctx) _ra711bba47Step26() {
	close(__ractx.v9)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47RangeValue28() {
	__ractx.t17 = __ractx.v9
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond31() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step33() {
	__ractx.v0.Fatal(__ractx.v11)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then32() {
	__ractx._ra711bba47Step33()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If30() {
	if __ractx._ra711bba47Cond31() {
		__ractx._ra711bba47Then32()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Loop29() {
	__ractx._ra711bba47If30()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Range27() {
	__ractx._ra711bba47RangeValue28()
	for __ractx.v11 = range __ractx.t17 {
		if _ra711bba47RunLoop(2, func() {
			__ractx._ra711bba47Loop29()
		}) {
			return
		}
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step34() {
	__ractx.v12, __ractx.v4 = __ractx.v2.Load(__ractx.v3.ID())
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond36() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step38() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then37() {
	__ractx._ra711bba47Step38()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If35() {
	if __ractx._ra711bba47Cond36() {
		__ractx._ra711bba47Then37()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond40() bool {
	return len(__ractx.v12.Events) != 2
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step42() {
	__ractx.v0.Fatalf("read %d records, want 2", len(__ractx.v12.Events))
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then41() {
	__ractx._ra711bba47Step42()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If39() {
	if __ractx._ra711bba47Cond40() {
		__ractx._ra711bba47Then41()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step43() {
	__ractx.v13 = map[int64]bool{}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47RangeValue45() {
	__ractx.t18 = __ractx.v12.Events
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond48() bool {
	return __ractx.v13[__ractx.v14.Seq]
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step50() {
	__ractx.v0.Fatalf("duplicate seq: %d", __ractx.v14.Seq)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then49() {
	__ractx._ra711bba47Step50()
}
