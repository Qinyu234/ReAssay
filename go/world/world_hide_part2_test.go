package world

import "reflect"

func (__ractx *_ra9219022fCtx) _ra9219022fStep21() {
	__ractx.v0.Fatal("hidden file still reported as existing")
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen20() {
	__ractx._ra9219022fStep21()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf17() {
	__ractx._ra9219022fIfInit19()
	if __ractx._ra9219022fCond18() {
		__ractx._ra9219022fThen20()
	}
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond23() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9219022fCtx) _ra9219022fIfInit24() {
	__ractx.v6 = __ractx.v1.Unhide("a.bin")
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep26() {
	__ractx.v0.Fatalf("unhide: %v", __ractx.v6)
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen25() {
	__ractx._ra9219022fStep26()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf22() {
	__ractx._ra9219022fIfInit24()
	if __ractx._ra9219022fCond23() {
		__ractx._ra9219022fThen25()
	}
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep27() {
	__ractx.v7, __ractx.v8 = __ractx.v1.ReadBytes("a.bin")
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond29() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep31() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen30() {
	__ractx._ra9219022fStep31()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf28() {
	if __ractx._ra9219022fCond29() {
		__ractx._ra9219022fThen30()
	}
}
func (__ractx *_ra9219022fCtx) _ra9219022fCond33() bool {
	return !reflect.DeepEqual(__ractx.v7, []byte{0, 1, 255})
}
func (__ractx *_ra9219022fCtx) _ra9219022fStep35() {
	__ractx.v0.Fatalf("bytes = %v", __ractx.v7)
}
func (__ractx *_ra9219022fCtx) _ra9219022fThen34() {
	__ractx._ra9219022fStep35()
}
func (__ractx *_ra9219022fCtx) _ra9219022fIf32() {
	if __ractx._ra9219022fCond33() {
		__ractx._ra9219022fThen34()
	}
}
func (__ractx *_ra9219022fCtx) execute() {
	__ractx._ra9219022fStep1()
	__ractx._ra9219022fIf2()
	__ractx._ra9219022fIf7()
	__ractx._ra9219022fIf12()
	__ractx._ra9219022fIf17()
	__ractx._ra9219022fIf22()
	__ractx._ra9219022fStep27()
	__ractx._ra9219022fIf28()
	__ractx._ra9219022fIf32()
}

var _ra9219022fReturn = &struct{}{}

type _ra9219022fLoop struct {
	id        int
	breakLoop bool
}

func _ra9219022fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
