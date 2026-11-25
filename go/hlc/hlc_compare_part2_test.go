package hlc

func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Loop7() {
	__ractx._racd4ee3e4Step8()
	__ractx._racd4ee3e4If9()
	__ractx._racd4ee3e4If14()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Range5() {
	__ractx._racd4ee3e4RangeValue6()
	for __ractx.v3 = range __ractx.t20 {
		if _racd4ee3e4RunLoop(2, func() {
			__ractx._racd4ee3e4Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Loop4() {
	__ractx._racd4ee3e4Range5()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Range2() {
	__ractx._racd4ee3e4RangeValue3()
	for __ractx.v2 = range __ractx.t19 {
		if _racd4ee3e4RunLoop(1, func() {
			__ractx._racd4ee3e4Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4RangeValue19() {
	__ractx.t21 = __ractx.v1
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4RangeValue22() {
	__ractx.t22 = __ractx.v1
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4RangeValue25() {
	__ractx.t23 = __ractx.v1
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step27() {
	__ractx.v11, __ractx.v12, __ractx.v13 = __ractx.v1[__ractx.v8], __ractx.v1[__ractx.v9], __ractx.v1[__ractx.v10]
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond29() bool {
	return _raAll(func() bool {
		return Compare(__ractx.v11, __ractx.v12) < 0
	}, func() bool {
		return Compare(__ractx.v12,
			__ractx.v13) < 0
	}, func() bool {
		return Compare(__ractx.v11, __ractx.v13) >= 0
	})
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step31() {
	__ractx.v0.Fatalf("transitivity failed: %v < %v < %v, but Compare(a,c)=%d",
		__ractx.v11, __ractx.v12, __ractx.v13, Compare(__ractx.v11, __ractx.v13))
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Then30() {
	__ractx._racd4ee3e4Step31()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4If28() {
	if __ractx._racd4ee3e4Cond29() {
		__ractx._racd4ee3e4Then30()
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Loop26() {
	__ractx._racd4ee3e4Step27()
	__ractx._racd4ee3e4If28()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Range24() {
	__ractx._racd4ee3e4RangeValue25()
	for __ractx.v10 = range __ractx.t23 {
		if _racd4ee3e4RunLoop(5, func() {
			__ractx._racd4ee3e4Loop26()
		}) {
			return
		}
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Loop23() {
	__ractx._racd4ee3e4Range24()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Range21() {
	__ractx._racd4ee3e4RangeValue22()
	for __ractx.v9 = range __ractx.t22 {
		if _racd4ee3e4RunLoop(4, func() {
			__ractx._racd4ee3e4Loop23()
		}) {
			return
		}
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Loop20() {
	__ractx._racd4ee3e4Range21()
}
