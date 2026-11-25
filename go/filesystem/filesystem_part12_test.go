package filesystem

func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step15() {
	__ractx.v0.Fatalf("records = %d", len(__ractx.v4))
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Then14() {
	__ractx._rac21e4f84Step15()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84If12() {
	if __ractx._rac21e4f84Cond13() {
		__ractx._rac21e4f84Then14()
	}
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84RangeValue17() {
	__ractx.t9 = __ractx.v4
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Cond20() bool {
	return __ractx.v7.Group != __ractx.v3.Group
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step22() {
	__ractx.v0.Errorf("record %d group = %q, want %q", __ractx.v7.Seq, __ractx.v7.Group, __ractx.v3.Group)
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Then21() {
	__ractx._rac21e4f84Step22()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84If19() {
	if __ractx._rac21e4f84Cond20() {
		__ractx._rac21e4f84Then21()
	}
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Cond24() bool {
	return __ractx.v7.Stage != __ractx.v6+1
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Step26() {
	__ractx.v0.Errorf("record %d stage = %d", __ractx.v7.Seq, __ractx.v7.Stage)
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Then25() {
	__ractx._rac21e4f84Step26()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84If23() {
	if __ractx._rac21e4f84Cond24() {
		__ractx._rac21e4f84Then25()
	}
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Loop18() {
	__ractx._rac21e4f84If19()
	__ractx._rac21e4f84If23()
}
func (__ractx *_rac21e4f84Ctx) _rac21e4f84Range16() {
	__ractx._rac21e4f84RangeValue17()
	for __ractx.v6, __ractx.v7 = range __ractx.t9 {
		if _rac21e4f84RunLoop(1, func() {
			__ractx._rac21e4f84Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_rac21e4f84Ctx) execute() {
	__ractx._rac21e4f84Step1()
	__ractx._rac21e4f84Step2()
	__ractx._rac21e4f84If3()
	__ractx._rac21e4f84Step7()
	__ractx._rac21e4f84If8()
	__ractx._rac21e4f84If12()
	__ractx._rac21e4f84Range16()
}

var _rac21e4f84Return = &struct{}{}

type _rac21e4f84Loop struct {
	id        int
	breakLoop bool
}

func _rac21e4f84RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac21e4f84RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac21e4f84Return {
		panic(value)
	}
}
