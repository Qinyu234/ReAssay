package world

func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond18() bool {
	return len(__ractx.v5) != 3
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step20() {
	__ractx.v0.Fatalf("records = %d, want 3", len(__ractx.v5))
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then19() {
	__ractx._ra5f9d8d34Step20()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If17() {
	if __ractx._ra5f9d8d34Cond18() {
		__ractx._ra5f9d8d34Then19()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond22() bool {
	return __ractx.v5[0].Prev != ""
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step24() {
	__ractx.v0.Fatalf("first prev = %q, want empty", __ractx.v5[0].Prev)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then23() {
	__ractx._ra5f9d8d34Step24()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If21() {
	if __ractx._ra5f9d8d34Cond22() {
		__ractx._ra5f9d8d34Then23()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34RangeValue26() {
	__ractx.t13 = __ractx.v5
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond29() bool {
	return __ractx.v7.Seq != int64(__ractx.v6+1)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step31() {
	__ractx.v0.Fatalf("seq[%d] = %d", __ractx.v6, __ractx.v7.Seq)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then30() {
	__ractx._ra5f9d8d34Step31()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If28() {
	if __ractx._ra5f9d8d34Cond29() {
		__ractx._ra5f9d8d34Then30()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond33() bool {
	return len(__ractx.v7.Hash) != 64
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step35() {
	__ractx.v0.Fatalf("hash[%d] = %q", __ractx.v6, __ractx.v7.Hash)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then34() {
	__ractx._ra5f9d8d34Step35()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If32() {
	if __ractx._ra5f9d8d34Cond33() {
		__ractx._ra5f9d8d34Then34()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond37() bool {
	return __ractx.v6 > 0 && __ractx.v7.Prev != __ractx.v5[__ractx.v6-1].Hash
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step39() {
	__ractx.v0.Fatalf("prev[%d] does not point at previous hash", __ractx.v6)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then38() {
	__ractx._ra5f9d8d34Step39()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If36() {
	if __ractx._ra5f9d8d34Cond37() {
		__ractx._ra5f9d8d34Then38()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Loop27() {
	__ractx._ra5f9d8d34If28()
	__ractx._ra5f9d8d34If32()
	__ractx._ra5f9d8d34If36()
}
