package world

func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Range25() {
	__ractx._ra5f9d8d34RangeValue26()
	for __ractx.v6, __ractx.v7 = range __ractx.t13 {
		if _ra5f9d8d34RunLoop(1, func() {
			__ractx._ra5f9d8d34Loop27()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step40() {
	__ractx.v8, __ractx.v9, __ractx.v3 = __ractx.v2.HeadHash()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond42() bool {
	return __ractx.v3 != nil || !__ractx.v9
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step44() {
	__ractx.v0.Fatalf("head hash: ok=%v err=%v", __ractx.v9, __ractx.v3)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then43() {
	__ractx._ra5f9d8d34Step44()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If41() {
	if __ractx._ra5f9d8d34Cond42() {
		__ractx._ra5f9d8d34Then43()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond46() bool {
	return __ractx.v8 != __ractx.v5[len(__ractx.v5)-1].Hash
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step48() {
	__ractx.v0.Fatalf("HeadHash = %q, want %q", __ractx.v8, __ractx.v5[len(__ractx.v5)-1].Hash)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then47() {
	__ractx._ra5f9d8d34Step48()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If45() {
	if __ractx._ra5f9d8d34Cond46() {
		__ractx._ra5f9d8d34Then47()
	}
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Cond50() bool {
	return __ractx.v11 != nil || __ractx.v10 != 3
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34IfInit51() {
	__ractx.v10, __ractx.v11 = __ractx.v2.Head()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Step53() {
	__ractx.v0.Fatalf("Head = %d, %v", __ractx.v10, __ractx.v11)
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34Then52() {
	__ractx._ra5f9d8d34Step53()
}
func (__ractx *_ra5f9d8d34Ctx) _ra5f9d8d34If49() {
	__ractx._ra5f9d8d34IfInit51()
	if __ractx._ra5f9d8d34Cond50() {
		__ractx._ra5f9d8d34Then52()
	}
}
func (__ractx *_ra5f9d8d34Ctx) execute() {
	__ractx._ra5f9d8d34Step1()
	__ractx._ra5f9d8d34If2()
	__ractx._ra5f9d8d34Step6()
	__ractx._ra5f9d8d34If7()
	__ractx._ra5f9d8d34Step12()
	__ractx._ra5f9d8d34If13()
	__ractx._ra5f9d8d34If17()
	__ractx._ra5f9d8d34If21()
	__ractx._ra5f9d8d34Range25()
	__ractx._ra5f9d8d34Step40()
	__ractx._ra5f9d8d34If41()
	__ractx._ra5f9d8d34If45()
	__ractx._ra5f9d8d34If49()
}

var _ra5f9d8d34Return = &struct{}{}

type _ra5f9d8d34Loop struct {
	id        int
	breakLoop bool
}

func _ra5f9d8d34RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
