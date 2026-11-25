package scheduler

func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Init16() {
	__ractx.v7 = __ractx.v6
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond17() bool {
	return __ractx.v7 < len(__ractx.v2)
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step19() {
	__ractx.v4[__ractx.v7].Err = ErrMaxTasks
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Loop18() {
	__ractx._ra5a3d2a17Step19()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Post20() {
	__ractx.v7++
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17For15() {
	__ractx._ra5a3d2a17Init16()
	for __ractx._ra5a3d2a17Cond17() {
		if _ra5a3d2a17RunLoop(2, func() {
			__ractx._ra5a3d2a17Loop18()
		}) {
			return
		}
		__ractx._ra5a3d2a17Post20()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Then13() {
	__ractx._ra5a3d2a17Step14()
	__ractx._ra5a3d2a17For15()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17If11() {
	if __ractx._ra5a3d2a17Cond12() {
		__ractx._ra5a3d2a17Then13()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond22() bool {
	return __ractx.v6 == 0
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Then23() {
	{
		__ractx.t3 = __ractx.v4
		panic(_ra5a3d2a17Return)
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17If21() {
	if __ractx._ra5a3d2a17Cond22() {
		__ractx._ra5a3d2a17Then23()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond25() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17IfInit26() {
	__ractx.v8 = __ractx.v1.Err()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Init29() {
	__ractx.v9 = 0
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond30() bool {
	return __ractx.v9 < __ractx.v6
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step32() {
	__ractx.v4[__ractx.v9].Err = __ractx.v8
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Loop31() {
	__ractx._ra5a3d2a17Step32()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Post33() {
	__ractx.v9++
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17For28() {
	__ractx._ra5a3d2a17Init29()
	for __ractx._ra5a3d2a17Cond30() {
		if _ra5a3d2a17RunLoop(3, func() {
			__ractx._ra5a3d2a17Loop31()
		}) {
			return
		}
		__ractx._ra5a3d2a17Post33()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Then27() {
	__ractx._ra5a3d2a17For28()
	{
		__ractx.t3 = __ractx.v4
		panic(_ra5a3d2a17Return)
	}
}
