package configuration_test

import (
	"os"
	"runtime"
)

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep74() {
	__ractx.v0.Fatalf("Stat: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen73() {
	__ractx._ra6c3ca0cdStep74()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf71() {
	if __ractx._ra6c3ca0cdCond72() {
		__ractx._ra6c3ca0cdThen73()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond76() bool {
	return runtime.GOOS != "windows"
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond79() bool {
	return __ractx.v13 != 0o600
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit80() {
	__ractx.v13 = __ractx.v12.Mode().Perm()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep82() {
	__ractx.v0.Fatalf("file permissions = %o, want 600", __ractx.v13)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen81() {
	__ractx._ra6c3ca0cdStep82()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf78() {
	__ractx._ra6c3ca0cdIfInit80()
	if __ractx._ra6c3ca0cdCond79() {
		__ractx._ra6c3ca0cdThen81()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep83() {
	__ractx.v14, __ractx.v15 = os.Stat(__ractx.v1)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond85() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep87() {
	__ractx.v0.Fatalf("Stat dir: %v", __ractx.v15)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen86() {
	__ractx._ra6c3ca0cdStep87()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf84() {
	if __ractx._ra6c3ca0cdCond85() {
		__ractx._ra6c3ca0cdThen86()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond89() bool {
	return __ractx.v16 != 0o700
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit90() {
	__ractx.v16 = __ractx.v14.Mode().Perm()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep92() {
	__ractx.v0.Fatalf("dir permissions = %o, want 700", __ractx.v16)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen91() {
	__ractx._ra6c3ca0cdStep92()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf88() {
	__ractx._ra6c3ca0cdIfInit90()
	if __ractx._ra6c3ca0cdCond89() {
		__ractx._ra6c3ca0cdThen91()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen77() {
	__ractx._ra6c3ca0cdIf78()
	__ractx._ra6c3ca0cdStep83()
	__ractx._ra6c3ca0cdIf84()
	__ractx._ra6c3ca0cdIf88()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf75() {
	if __ractx._ra6c3ca0cdCond76() {
		__ractx._ra6c3ca0cdThen77()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep93() {
	__ractx.v17, __ractx.v6 = os.ReadFile(__ractx.v2)
}
