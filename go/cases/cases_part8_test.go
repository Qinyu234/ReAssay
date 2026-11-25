package cases

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIf14() {
	if __ractx._ra9d0b8e3bCond15() {
		__ractx._ra9d0b8e3bThen16()
	}
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bCond19() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIfInit20() {
	__ractx.v7 = os.Symlink(filepath.Join(__ractx.v1, "file.txt"), filepath.Join(__ractx.v1, "link.txt"))
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep22() {
	__ractx.v0.Skipf("symlinks are unavailable: %v", __ractx.v7)
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bThen21() {
	__ractx._ra9d0b8e3bStep22()
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIf18() {
	__ractx._ra9d0b8e3bIfInit20()
	if __ractx._ra9d0b8e3bCond19() {
		__ractx._ra9d0b8e3bThen21()
	}
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bCond24() bool {
	return __ractx.v8 == nil
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIfInit25() {
	__ractx.v8 = copyTree(__ractx.v1, filepath.Join(__ractx.v2, "second"))
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bStep27() {
	__ractx.v0.Fatal("symlink was copied")
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bThen26() {
	__ractx._ra9d0b8e3bStep27()
}
func (__ractx *_ra9d0b8e3bCtx) _ra9d0b8e3bIf23() {
	__ractx._ra9d0b8e3bIfInit25()
	if __ractx._ra9d0b8e3bCond24() {
		__ractx._ra9d0b8e3bThen26()
	}
}
func (__ractx *_ra9d0b8e3bCtx) execute() {
	__ractx._ra9d0b8e3bStep1()
	__ractx._ra9d0b8e3bStep2()
	__ractx._ra9d0b8e3bIf3()
	__ractx._ra9d0b8e3bIf8()
	__ractx._ra9d0b8e3bStep13()
	__ractx._ra9d0b8e3bIf14()
	__ractx._ra9d0b8e3bIf18()
	__ractx._ra9d0b8e3bIf23()
}

var _ra9d0b8e3bReturn = &struct{}{}

type _ra9d0b8e3bLoop struct {
	id        int
	breakLoop bool
}

func _ra9d0b8e3bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9d0b8e3bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9d0b8e3bReturn {
		panic(value)
	}
}
func _ra9d0b8e3bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9d0b8e3bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9d0b8e3bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9d0b8e3bLoop)
	if !_ra9d0b8e3bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
