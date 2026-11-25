package world

import "errors"

func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep20() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcThen19() {
	__ractx._ra2dad0adcStep20()
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIf16() {
	__ractx._ra2dad0adcIfInit18()
	if __ractx._ra2dad0adcCond17() {
		__ractx._ra2dad0adcThen19()
	}
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep21() {
	__ractx.v8, __ractx.v9, __ractx.v4 = __ractx.v1.objects.get(__ractx.v3)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcCond23() bool {
	return !errors.Is(__ractx.v4, (ErrBlobCorrupt{Digest: __ractx.v3}))
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep25() {
	__ractx.v0.Fatalf("get = (%q, %v, %v), want ErrBlobCorrupt", __ractx.v8, __ractx.v9, __ractx.v4)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcThen24() {
	__ractx._ra2dad0adcStep25()
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIf22() {
	if __ractx._ra2dad0adcCond23() {
		__ractx._ra2dad0adcThen24()
	}
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcCond27() bool {
	return __ractx.v9 || __ractx.v8 != nil
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcStep29() {
	__ractx.v0.Fatalf("tampered bytes should not be returned: %q", __ractx.v8)
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcThen28() {
	__ractx._ra2dad0adcStep29()
}
func (__ractx *_ra2dad0adcCtx) _ra2dad0adcIf26() {
	if __ractx._ra2dad0adcCond27() {
		__ractx._ra2dad0adcThen28()
	}
}
func (__ractx *_ra2dad0adcCtx) execute() {
	__ractx._ra2dad0adcStep1()
	__ractx._ra2dad0adcIf2()
	__ractx._ra2dad0adcStep6()
	__ractx._ra2dad0adcIf7()
	__ractx._ra2dad0adcIf11()
	__ractx._ra2dad0adcStep15()
	__ractx._ra2dad0adcIf16()
	__ractx._ra2dad0adcStep21()
	__ractx._ra2dad0adcIf22()
	__ractx._ra2dad0adcIf26()
}

var _ra2dad0adcReturn = &struct{}{}

type _ra2dad0adcLoop struct {
	id        int
	breakLoop bool
}

func _ra2dad0adcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2dad0adcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2dad0adcReturn {
		panic(value)
	}
}
func _ra2dad0adcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2dad0adcRecoverLoop(id, recover())
	}()
	fn()
	return
}
