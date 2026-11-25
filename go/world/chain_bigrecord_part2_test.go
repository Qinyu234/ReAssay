package world

func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond18() bool {
	return __ractx.v7.Size() <= 16<<20
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep20() {
	__ractx.v0.Fatalf("chain is only %d bytes; this case does not exceed the old li"+
		"mit, so it verifies nothing", __ractx.v7.Size())
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen19() {
	__ractx._raa8d7f0bdStep20()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf17() {
	if __ractx._raa8d7f0bdCond18() {
		__ractx._raa8d7f0bdThen19()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep21() {
	__ractx.v8, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond23() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep25() {
	__ractx.v0.Fatalf("reading back the big record failed (this is where the old im"+"plementation died): %v", __ractx.v3)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen24() {
	__ractx._raa8d7f0bdStep25()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf22() {
	if __ractx._raa8d7f0bdCond23() {
		__ractx._raa8d7f0bdThen24()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond27() bool {
	return len(__ractx.v8) != 1
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep29() {
	__ractx.v0.Fatalf("read %d records, want 1", len(__ractx.v8))
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen28() {
	__ractx._raa8d7f0bdStep29()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf26() {
	if __ractx._raa8d7f0bdCond27() {
		__ractx._raa8d7f0bdThen28()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond31() bool {
	return __ractx.v9 != len(__ractx.v4)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIfInit32() {
	__ractx.v9 = len(__ractx.v8[0].Pairs[0].Forward.Content)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep34() {
	__ractx.v0.Fatalf("read back %d content bytes, wrote %d bytes", __ractx.v9, len(__ractx.v4))
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen33() {
	__ractx._raa8d7f0bdStep34()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf30() {
	__ractx._raa8d7f0bdIfInit32()
	if __ractx._raa8d7f0bdCond31() {
		__ractx._raa8d7f0bdThen33()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond36() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIfInit37() {
	__ractx.v10 = __ractx.v2.Verify()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep39() {
	__ractx.v0.Fatalf("the big record made verification fail: %v", __ractx.v10)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen38() {
	__ractx._raa8d7f0bdStep39()
}
