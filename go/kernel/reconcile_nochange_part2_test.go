package kernel

func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step21() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then20() {
	__ractx._ra40cc0063Step21()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If18() {
	if __ractx._ra40cc0063Cond19() {
		__ractx._ra40cc0063Then20()
	}
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond23() bool {
	return _raAny(func() bool {
		return __ractx.v6.Created
	}, func() bool {
		return __ractx.v6.Pairs != 0
	}, func() bool {
		return __ractx.v6.Seq != 0
	})
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step25() {
	__ractx.v0.Fatalf("recorded a change despite no modification: %+v", __ractx.v6)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then24() {
	__ractx._ra40cc0063Step25()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If22() {
	if __ractx._ra40cc0063Cond23() {
		__ractx._ra40cc0063Then24()
	}
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step26() {
	__ractx.v7, __ractx.v5 = __ractx.v1.Chain().Head()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond28() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step30() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then29() {
	__ractx._ra40cc0063Step30()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If27() {
	if __ractx._ra40cc0063Cond28() {
		__ractx._ra40cc0063Then29()
	}
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Cond32() bool {
	return __ractx.v7 != __ractx.v4
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Step34() {
	__ractx.v0.Fatalf("chain head changed from %d to %d despite no modification", __ractx.v4, __ractx.v7)
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063Then33() {
	__ractx._ra40cc0063Step34()
}
func (__ractx *_ra40cc0063Ctx) _ra40cc0063If31() {
	if __ractx._ra40cc0063Cond32() {
		__ractx._ra40cc0063Then33()
	}
}
func (__ractx *_ra40cc0063Ctx) execute() {
	__ractx._ra40cc0063Step1()
	__ractx._ra40cc0063If2()
	__ractx._ra40cc0063If7()
	__ractx._ra40cc0063Step12()
	__ractx._ra40cc0063If13()
	__ractx._ra40cc0063Step17()
	__ractx._ra40cc0063If18()
	__ractx._ra40cc0063If22()
	__ractx._ra40cc0063Step26()
	__ractx._ra40cc0063If27()
	__ractx._ra40cc0063If31()
}

var _ra40cc0063Return = &struct{}{}

type _ra40cc0063Loop struct {
	id        int
	breakLoop bool
}

func _ra40cc0063RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
