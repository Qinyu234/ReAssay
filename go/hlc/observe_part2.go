package hlc

func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20If15() {
	if __ractx._rafb3e4b20Cond16() {
		__ractx._rafb3e4b20Then17()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Case20() bool {
	return __ractx.v6 == __ractx.v0.wall && __ractx.v6 == __ractx.v1.Wall
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step22() {
	__ractx.v7 = uint64(max(__ractx.v0.counter, __ractx.v1.Counter)) + 1
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20CaseBody21() {
	__ractx._rafb3e4b20Step22()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Case23() bool {
	return __ractx.v6 == __ractx.v0.wall
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step25() {
	__ractx.v7 = uint64(__ractx.v0.counter) + 1
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20CaseBody24() {
	__ractx._rafb3e4b20Step25()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Case26() bool {
	return __ractx.v6 == __ractx.v1.Wall
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step28() {
	__ractx.v7 = uint64(__ractx.v1.Counter) + 1
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20CaseBody27() {
	__ractx._rafb3e4b20Step28()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Step30() {
	__ractx.v7 = 0
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20SwitchDefault29() {
	__ractx._rafb3e4b20Step30()
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Case31() {
	if __ractx._rafb3e4b20Case26() {
		__ractx._rafb3e4b20CaseBody27()
		return
	} else {
		__ractx._rafb3e4b20SwitchDefault29()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Case32() {
	if __ractx._rafb3e4b20Case23() {
		__ractx._rafb3e4b20CaseBody24()
		return
	} else {
		__ractx._rafb3e4b20Case31()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Case33() {
	if __ractx._rafb3e4b20Case20() {
		__ractx._rafb3e4b20CaseBody21()
		return
	} else {
		__ractx._rafb3e4b20Case32()
	}
}
func (__ractx *_rafb3e4b20Ctx) _rafb3e4b20Switch19() {
	__ractx._rafb3e4b20Case33()
}
func (__ractx *_rafb3e4b20Ctx) execute() {
	__ractx._rafb3e4b20Step1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rafb3e4b20Step2()
	__ractx._rafb3e4b20If3()
	__ractx._rafb3e4b20Step10()
	__ractx._rafb3e4b20If11()
	__ractx._rafb3e4b20If15()
	{
		__ractx.v7 = *new(uint64)
	}
	__ractx._rafb3e4b20Switch19()
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.advanceLocked(__ractx.v6, __ractx.v7), nil
		panic(_rafb3e4b20Return)
	}
}

var _rafb3e4b20Return = &struct{}{}
