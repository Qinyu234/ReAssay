package world

import "time"

func (__ractx *_ra18184b92Ctx) _ra18184b92Cond16() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step18() {
	__ractx.v0.Fatalf("Capture: %v", __ractx.v6)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Then17() {
	__ractx._ra18184b92Step18()
}
func (__ractx *_ra18184b92Ctx) _ra18184b92If15() {
	if __ractx._ra18184b92Cond16() {
		__ractx._ra18184b92Then17()
	}
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Cond20() bool {
	return len(__ractx.v9.Files) != __ractx.v11
}
func (__ractx *_ra18184b92Ctx) _ra18184b92IfInit21() {
	__ractx.v11 = __ractx.v1 + 1
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step23() {
	__ractx.v0.Fatalf("snapshot has %d files, want %d", len(__ractx.v9.Files), __ractx.v11)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Then22() {
	__ractx._ra18184b92Step23()
}
func (__ractx *_ra18184b92Ctx) _ra18184b92If19() {
	__ractx._ra18184b92IfInit21()
	if __ractx._ra18184b92Cond20() {
		__ractx._ra18184b92Then22()
	}
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step24() {
	__ractx.v12 = verifyScaleSnapshot(__ractx.v0, __ractx.v9, __ractx.v1, __ractx.v2, __ractx.v5)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step25() {
	__ractx.v13 = blobBytes(__ractx.v0, __ractx.v7)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step26() {
	__ractx.v0.Logf("Capture of %d files took %v (%v per file on average)",
		len(__ractx.v9.Files), __ractx.v10, __ractx.v10/time.Duration(len(__ractx.v9.Files)))
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step27() {
	__ractx.v0.Logf("raw bytes %d, object store on disk %d, compression ratio %.3f",
		__ractx.v12, __ractx.v13, float64(__ractx.v13)/float64(__ractx.v12))
}
func (__ractx *_ra18184b92Ctx) execute() {
	__ractx._ra18184b92Step1()
	__ractx._ra18184b92If2()
	__ractx._ra18184b92Step7()
	__ractx._ra18184b92If8()
	__ractx._ra18184b92Step12()
	__ractx._ra18184b92Step13()
	__ractx._ra18184b92Step14()
	__ractx._ra18184b92If15()
	__ractx._ra18184b92If19()
	__ractx._ra18184b92Step24()
	__ractx._ra18184b92Step25()
	__ractx._ra18184b92Step26()
	__ractx._ra18184b92Step27()
}

var _ra18184b92Return = &struct{}{}

type _ra18184b92Loop struct {
	id        int
	breakLoop bool
}

func _ra18184b92RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra18184b92RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra18184b92Return {
		panic(value)
	}
}
func _ra18184b92RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra18184b92RecoverLoop(id, recover())
	}()
	fn()
	return
}
