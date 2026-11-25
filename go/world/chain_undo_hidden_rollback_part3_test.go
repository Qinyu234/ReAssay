package world

func (__ractx *_raadd23c61Ctx) _raadd23c61If36() {
	if __ractx._raadd23c61Cond37() {
		__ractx._raadd23c61Then38()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond41() bool {
	return __ractx.v11 == nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61IfInit42() {
	_, __ractx.v11 = __ractx.v2.UndoN(__ractx.v1, 2)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step44() {
	__ractx.v0.Fatal("the second inverse is not applicable but the undo succeeded")
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then43() {
	__ractx._raadd23c61Step44()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If40() {
	__ractx._raadd23c61IfInit42()
	if __ractx._raadd23c61Cond41() {
		__ractx._raadd23c61Then43()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step45() {
	__ractx.v12, __ractx.v3 = __ractx.v1.snapshot()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond47() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step49() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then48() {
	__ractx._raadd23c61Step49()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If46() {
	if __ractx._raadd23c61Cond47() {
		__ractx._raadd23c61Then48()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step50() {
	assertSnapshotsEqual(__ractx.v0, __ractx.v1, __ractx.v8,
		__ractx.v12, "the world differs after rollback from before the undo")
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Cond52() bool {
	return !__ractx.v1.IsHidden("p")
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step54() {
	__ractx.v0.Fatal("p lost its hidden marker after rollback")
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Then53() {
	__ractx._raadd23c61Step54()
}
func (__ractx *_raadd23c61Ctx) _raadd23c61If51() {
	if __ractx._raadd23c61Cond52() {
		__ractx._raadd23c61Then53()
	}
}
func (__ractx *_raadd23c61Ctx) _raadd23c61Step55() {
	assertHiddenBytes(__ractx.v0, __ractx.v9, __ractx.v10)
	assertNoPending(__ractx.v0, __ractx.v2)
}
func (__ractx *_raadd23c61Ctx) execute() {
	__ractx._raadd23c61Step1()
	__ractx._raadd23c61If2()
	__ractx._raadd23c61If6()
	__ractx._raadd23c61Step11()
	__ractx._raadd23c61If12()
	__ractx._raadd23c61If16()
	__ractx._raadd23c61If21()
	__ractx._raadd23c61Step26()
	__ractx._raadd23c61If27()
	__ractx._raadd23c61Step31()
	__ractx._raadd23c61If32()
	__ractx._raadd23c61If36()
	__ractx._raadd23c61If40()
	__ractx._raadd23c61Step45()
	__ractx._raadd23c61If46()
	__ractx._raadd23c61Step50()
	__ractx._raadd23c61If51()
	__ractx._raadd23c61Step55()
}

var _raadd23c61Return = &struct{}{}
