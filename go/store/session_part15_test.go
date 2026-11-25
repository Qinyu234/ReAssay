package store

func (__ractx *_ra815604c1Ctx) _ra815604c1Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra815604c1Ctx) _ra815604c1IfInit19() {
	__ractx.v6 = __ractx.v5.Kill("disk session killed")
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then20() {
	__ractx._ra815604c1Step21()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If17() {
	__ractx._ra815604c1IfInit19()
	if __ractx._ra815604c1Cond18() {
		__ractx._ra815604c1Then20()
	}
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Cond23() bool {
	return !__ractx.v5.Killed()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step25() {
	__ractx.v0.Fatal("Killed should be true after killing the disk session")
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then24() {
	__ractx._ra815604c1Step25()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If22() {
	if __ractx._ra815604c1Cond23() {
		__ractx._ra815604c1Then24()
	}
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step26() {
	__ractx.v7, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then29() {
	__ractx._ra815604c1Step30()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If27() {
	if __ractx._ra815604c1Cond28() {
		__ractx._ra815604c1Then29()
	}
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Cond32() bool {
	return _raAny(func() bool {
		return !__ractx.v7.Killed()
	}, func() bool {
		return len(__ractx.v7.Events) != 2
	}, func() bool {
		return __ractx.v7.Events[1].Type != "kill"
	})
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Step34() {
	__ractx.v0.Fatalf("reading back after killing the disk session is wrong: %+v", __ractx.v7.Events)
}
func (__ractx *_ra815604c1Ctx) _ra815604c1Then33() {
	__ractx._ra815604c1Step34()
}
func (__ractx *_ra815604c1Ctx) _ra815604c1If31() {
	if __ractx._ra815604c1Cond32() {
		__ractx._ra815604c1Then33()
	}
}
func (__ractx *_ra815604c1Ctx) execute() {
	__ractx._ra815604c1Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra815604c1Step2()
	__ractx._ra815604c1If3()
	__ractx._ra815604c1If7()
	__ractx._ra815604c1Step12()
	__ractx._ra815604c1If13()
	__ractx._ra815604c1If17()
	__ractx._ra815604c1If22()
	__ractx._ra815604c1Step26()
	__ractx._ra815604c1If27()
	__ractx._ra815604c1If31()
}

var _ra815604c1Return = &struct{}{}
