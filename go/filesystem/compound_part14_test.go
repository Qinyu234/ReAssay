package filesystem

func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then10() {
	__ractx._rafbc89e75Step11()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If8() {
	if __ractx._rafbc89e75Cond9() {
		__ractx._rafbc89e75Then10()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75RangeValue13() {
	__ractx.t12 = __ractx.v5
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond16() bool {
	return __ractx.v7.Group != __ractx.v4.Group
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step18() {
	__ractx.v0.Errorf("record %d group = %q, want %q", __ractx.v7.Seq, __ractx.v7.Group, __ractx.v4.Group)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then17() {
	__ractx._rafbc89e75Step18()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If15() {
	if __ractx._rafbc89e75Cond16() {
		__ractx._rafbc89e75Then17()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond20() bool {
	return __ractx.v7.Stage < 1
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step22() {
	__ractx.v0.Errorf("record %d has no stage", __ractx.v7.Seq)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then21() {
	__ractx._rafbc89e75Step22()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If19() {
	if __ractx._rafbc89e75Cond20() {
		__ractx._rafbc89e75Then21()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Loop14() {
	__ractx._rafbc89e75If15()
	__ractx._rafbc89e75If19()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Range12() {
	__ractx._rafbc89e75RangeValue13()
	for _, __ractx.v7 = range __ractx.t12 {
		if _rafbc89e75RunLoop(1, func() {
			__ractx._rafbc89e75Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond24() bool {
	return __ractx.v5[0].Stage == __ractx.v5[1].Stage
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step26() {
	__ractx.v0.Errorf("both records share stage %d", __ractx.v5[0].Stage)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then25() {
	__ractx._rafbc89e75Step26()
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75If23() {
	if __ractx._rafbc89e75Cond24() {
		__ractx._rafbc89e75Then25()
	}
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step27() {
	__ractx.v8, __ractx.v6 = __ractx.v3.UndoGroup(__ractx.v2, __ractx.v4.Group)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Cond29() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Step31() {
	__ractx.v0.Fatalf("undo -g: %v", __ractx.v6)
}
func (__ractx *_rafbc89e75Ctx) _rafbc89e75Then30() {
	__ractx._rafbc89e75Step31()
}
