package auth

import (
	"os"
	"path/filepath"
)

func (__ractx *_rac8e6f9daCtx) _rac8e6f9daFor2() {
	for {
		if _rac8e6f9daRunLoop(1, func() {
			__ractx._rac8e6f9daLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daRangeValue14() {
	__ractx.t8 = tripwireWhitelist
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daCond17() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daIfInit18() {
	_, __ractx.v5 = os.Stat(filepath.Join(__ractx.v2, filepath.FromSlash(__ractx.v4)))
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daStep20() {
	__ractx.v0.Errorf("file for whitelist entry %q does not exist: %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daThen19() {
	__ractx._rac8e6f9daStep20()
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daIf16() {
	__ractx._rac8e6f9daIfInit18()
	if __ractx._rac8e6f9daCond17() {
		__ractx._rac8e6f9daThen19()
	}
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daLoop15() {
	__ractx._rac8e6f9daIf16()
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daRange13() {
	__ractx._rac8e6f9daRangeValue14()
	for __ractx.v4 = range __ractx.t8 {
		if _rac8e6f9daRunLoop(2, func() {
			__ractx._rac8e6f9daLoop15()
		}) {
			return
		}
	}
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daStep21() {
	__ractx.v6 = filepath.Walk(__ractx.v2, func(path string, entry os.FileInfo, walkErr error) error {
		return (&reassayLitf707ee51Capture{v0: __ractx}).reassayLitf707ee51(path, entry, walkErr)
	},
	)
}
func tripwireAllowed(path string) bool {
	if _, ok := tripwireWhitelist[path]; ok {
		return true
	}
	_, ok := tripwireWhitelist[tripwirePartRE.ReplaceAllString(path, "")]
	return ok
}

func (__ractx *_rac8e6f9daCtx) _rac8e6f9daCond23() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daStep25() {
	__ractx.v0.Fatalf("scan failed: %v", __ractx.v6)
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daThen24() {
	__ractx._rac8e6f9daStep25()
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daIf22() {
	if __ractx._rac8e6f9daCond23() {
		__ractx._rac8e6f9daThen24()
	}
}
func (__ractx *_rac8e6f9daCtx) execute() {
	__ractx._rac8e6f9daStep1()
	__ractx._rac8e6f9daFor2()
	__ractx._rac8e6f9daRange13()
	__ractx._rac8e6f9daStep21()
	__ractx._rac8e6f9daIf22()
}

var _rac8e6f9daReturn = &struct{}{}

type _rac8e6f9daLoop struct {
	id        int
	breakLoop bool
}
