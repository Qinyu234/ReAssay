package bash

func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step19() {
	__ractx.v0.Fatalf("exit = %d, want 1", __ractx.v4)
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then18() {
	__ractx._ra2bf65717Step19()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If16() {
	if __ractx._ra2bf65717Cond17() {
		__ractx._ra2bf65717Then18()
	}
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond21() bool {
	return len(__ractx.v5) != 0
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step23() {
	__ractx.v0.Fatalf("a failed command must not produce instructions: %v", __ractx.v5)
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then22() {
	__ractx._ra2bf65717Step23()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If20() {
	if __ractx._ra2bf65717Cond21() {
		__ractx._ra2bf65717Then22()
	}
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond25() bool {
	return __ractx.v6
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717IfInit26() {
	__ractx.v6, _ = __ractx.v1.IsDir("a")
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step28() {
	__ractx.v0.Fatal("mv created parent directory a/")
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then27() {
	__ractx._ra2bf65717Step28()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If24() {
	__ractx._ra2bf65717IfInit26()
	if __ractx._ra2bf65717Cond25() {
		__ractx._ra2bf65717Then27()
	}
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond30() bool {
	return len(__ractx.v7) != 1 || __ractx.v7[0] != "src"
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717IfInit31() {
	__ractx.v7, _ = __ractx.v1.List()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step33() {
	__ractx.v0.Fatalf("world was modified: %v", __ractx.v7)
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then32() {
	__ractx._ra2bf65717Step33()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If29() {
	__ractx._ra2bf65717IfInit31()
	if __ractx._ra2bf65717Cond30() {
		__ractx._ra2bf65717Then32()
	}
}
func (__ractx *_ra2bf65717Ctx) execute() {
	__ractx._ra2bf65717Step1()
	__ractx._ra2bf65717If2()
	__ractx._ra2bf65717If6()
	__ractx._ra2bf65717Step11()
	__ractx._ra2bf65717If12()
	__ractx._ra2bf65717If16()
	__ractx._ra2bf65717If20()
	__ractx._ra2bf65717If24()
	__ractx._ra2bf65717If29()
}

var _ra2bf65717Return = &struct{}{}

type _ra2bf65717Loop struct {
	id        int
	breakLoop bool
}

func _ra2bf65717RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
