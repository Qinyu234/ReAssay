package filesystem

func (__ractx *_raa16f41a8Ctx) _raa16f41a8If14() {
	__ractx._raa16f41a8IfInit16()
	if __ractx._raa16f41a8Cond15() {
		__ractx._raa16f41a8Then17()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step19() {
	__ractx.v7, __ractx.v8 = __ractx.v3.Records()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond21() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step23() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then22() {
	__ractx._raa16f41a8Step23()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If20() {
	if __ractx._raa16f41a8Cond21() {
		__ractx._raa16f41a8Then22()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond25() bool {
	return _raAny(func() bool {
		return len(__ractx.v7) != 1
	}, func() bool {
		return len(__ractx.v7[0].Pairs) != 1
	}, func() bool {
		return __ractx.v7[0].Pairs[0].Forward.Kind != "fs.redirect"
	})
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step27() {
	__ractx.v0.Fatalf("record is wrong: %+v", __ractx.v7)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then26() {
	__ractx._raa16f41a8Step27()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If24() {
	if __ractx._raa16f41a8Cond25() {
		__ractx._raa16f41a8Then26()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond29() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8IfInit30() {
	_, __ractx.v9 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step32() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v9)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then31() {
	__ractx._raa16f41a8Step32()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If28() {
	__ractx._raa16f41a8IfInit30()
	if __ractx._raa16f41a8Cond29() {
		__ractx._raa16f41a8Then31()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond34() bool {
	return __ractx.v10
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8IfInit35() {
	__ractx.v10, _ = __ractx.v2.ExistsFile("a.txt")
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step37() {
	__ractx.v0.Fatal("the newly created file should disappear after undo")
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then36() {
	__ractx._raa16f41a8Step37()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If33() {
	__ractx._raa16f41a8IfInit35()
	if __ractx._raa16f41a8Cond34() {
		__ractx._raa16f41a8Then36()
	}
}
