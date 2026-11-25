package executor

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra1a74192eCtx) _ra1a74192eStep21() {
	__ractx.v0.Fatalf("denial exit code = %d", __ractx.v7.ExitCode)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eThen20() {
	__ractx._ra1a74192eStep21()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIf18() {
	if __ractx._ra1a74192eCond19() {
		__ractx._ra1a74192eThen20()
	}
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep22() {
	__ractx.v8, __ractx.v4 = os.ReadFile(filepath.Join(__ractx.v1, "a.txt"))
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eCond24() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep26() {
	__ractx.v0.Fatalf("read file: %v", __ractx.v4)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eThen25() {
	__ractx._ra1a74192eStep26()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIf23() {
	if __ractx._ra1a74192eCond24() {
		__ractx._ra1a74192eThen25()
	}
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eCond28() bool {
	return string(__ractx.v8) != "one\n"
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eStep30() {
	__ractx.v0.Fatalf("a.txt was overwritten with %q", __ractx.v8)
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eThen29() {
	__ractx._ra1a74192eStep30()
}
func (__ractx *_ra1a74192eCtx) _ra1a74192eIf27() {
	if __ractx._ra1a74192eCond28() {
		__ractx._ra1a74192eThen29()
	}
}
func (__ractx *_ra1a74192eCtx) execute() {
	__ractx._ra1a74192eStep1()
	__ractx._ra1a74192eIf2()
	__ractx._ra1a74192eStep7()
	__ractx._ra1a74192eIf8()
	__ractx._ra1a74192eStep12()
	__ractx._ra1a74192eStep13()
	__ractx._ra1a74192eIf14()
	__ractx._ra1a74192eIf18()
	__ractx._ra1a74192eStep22()
	__ractx._ra1a74192eIf23()
	__ractx._ra1a74192eIf27()
}

var _ra1a74192eReturn = &struct{}{}

type _ra1a74192eLoop struct {
	id        int
	breakLoop bool
}

func _ra1a74192eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1a74192eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1a74192eReturn {
		panic(value)
	}
}
func _ra1a74192eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1a74192eRecoverLoop(id, recover())
	}()
	fn()
	return
}
