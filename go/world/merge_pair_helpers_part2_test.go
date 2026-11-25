package world

func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step20() {
	__ractx.v0.Fatalf("forward replay = %q, want %q", __ractx.v7, __ractx.v4)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then19() {
	__ractx._ra40ddfd99Step20()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If17() {
	if __ractx._ra40ddfd99Cond18() {
		__ractx._ra40ddfd99Then19()
	}
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond22() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99IfInit23() {
	__ractx.v9 = __ractx.v2.Inverse.Apply(__ractx.v1)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step25() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then24() {
	__ractx._ra40ddfd99Step25()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If21() {
	__ractx._ra40ddfd99IfInit23()
	if __ractx._ra40ddfd99Cond22() {
		__ractx._ra40ddfd99Then24()
	}
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step26() {
	__ractx.v7, __ractx.v8 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step30() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then29() {
	__ractx._ra40ddfd99Step30()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If27() {
	if __ractx._ra40ddfd99Cond28() {
		__ractx._ra40ddfd99Then29()
	}
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Cond32() bool {
	return string(__ractx.v7) != string(__ractx.v3)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Step34() {
	__ractx.v0.Fatalf("inverse = %q, want %q", __ractx.v7, __ractx.v3)
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99Then33() {
	__ractx._ra40ddfd99Step34()
}
func (__ractx *_ra40ddfd99Ctx) _ra40ddfd99If31() {
	if __ractx._ra40ddfd99Cond32() {
		__ractx._ra40ddfd99Then33()
	}
}
func (__ractx *_ra40ddfd99Ctx) execute() {
	__ractx._ra40ddfd99Step1()
	__ractx._ra40ddfd99If2()
	__ractx._ra40ddfd99If7()
	__ractx._ra40ddfd99Step12()
	__ractx._ra40ddfd99If13()
	__ractx._ra40ddfd99If17()
	__ractx._ra40ddfd99If21()
	__ractx._ra40ddfd99Step26()
	__ractx._ra40ddfd99If27()
	__ractx._ra40ddfd99If31()
}

var _ra40ddfd99Return = &struct{}{}

type _ra40ddfd99Loop struct {
	id        int
	breakLoop bool
}

func _ra40ddfd99RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
