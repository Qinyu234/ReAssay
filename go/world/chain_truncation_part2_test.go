package world

func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step17() {
	__ractx.v8, __ractx.v5, __ractx.v3 = __ractx.v2.HeadHash()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond19() bool {
	return __ractx.v3 != nil || !__ractx.v5
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step21() {
	__ractx.v0.Fatalf("head after truncate: ok=%v err=%v", __ractx.v5, __ractx.v3)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then20() {
	__ractx._ra8f907e84Step21()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If18() {
	if __ractx._ra8f907e84Cond19() {
		__ractx._ra8f907e84Then20()
	}
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond23() bool {
	return __ractx.v8 == __ractx.v4
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step25() {
	__ractx.v0.Fatal("truncation did not change the head hash; test setup is wrong")
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then24() {
	__ractx._ra8f907e84Step25()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If22() {
	if __ractx._ra8f907e84Cond23() {
		__ractx._ra8f907e84Then24()
	}
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step26() {
	writeChainRaw(__ractx.v0, __ractx.v2, nil)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond28() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84IfInit29() {
	__ractx.v9 = __ractx.v2.Verify()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step31() {
	__ractx.v0.Fatalf("empty chain: %v", __ractx.v9)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then30() {
	__ractx._ra8f907e84Step31()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If27() {
	__ractx._ra8f907e84IfInit29()
	if __ractx._ra8f907e84Cond28() {
		__ractx._ra8f907e84Then30()
	}
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond33() bool {
	return __ractx.v11 != nil || __ractx.v10
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84IfInit34() {
	_, __ractx.v10, __ractx.v11 = __ractx.v2.HeadHash()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step36() {
	__ractx.v0.Fatalf("empty chain head: ok=%v err=%v", __ractx.v10, __ractx.v11)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then35() {
	__ractx._ra8f907e84Step36()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If32() {
	__ractx._ra8f907e84IfInit34()
	if __ractx._ra8f907e84Cond33() {
		__ractx._ra8f907e84Then35()
	}
}
