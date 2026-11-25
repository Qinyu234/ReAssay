package desktop

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func (__ractx *_ra45451bc2Ctx) _ra45451bc2If14() {
	if __ractx._ra45451bc2Cond15() {
		__ractx._ra45451bc2Then16()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step17() {
	__ractx.v7 = __ractx.v1.Stdout
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond19() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step21() {
	__ractx.v7 = os.Stdout
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then20() {
	__ractx._ra45451bc2Step21()
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If18() {
	if __ractx._ra45451bc2Cond19() {
		__ractx._ra45451bc2Then20()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step22() {
	__ractx.v8 = __ractx.v1.Stderr
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond24() bool {
	return __ractx.v8 == nil
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step26() {
	__ractx.v8 = os.Stderr
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then25() {
	__ractx._ra45451bc2Step26()
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If23() {
	if __ractx._ra45451bc2Cond24() {
		__ractx._ra45451bc2Then25()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step27() {
	__ractx.v9 = __ractx.v1.Handler
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond29() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step31() {
	__ractx.v9 = Handler(__ractx.v1.StaticDir)
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then30() {
	__ractx._ra45451bc2Step31()
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If28() {
	if __ractx._ra45451bc2Cond29() {
		__ractx._ra45451bc2Then30()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step32() {
	__ractx.v10 = &http.Server{Handler: __ractx.v9, ReadHeaderTimeout: 5 * time.Second}
	fmt.Fprintf(__ractx.v7, "ReAssay desktop\n%s\n", __ractx.v6)
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond34() bool {
	return !__ractx.v1.NoBrowser
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step36() {
	openBrowser(__ractx.v1, __ractx.v6, __ractx.v8)
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then35() {
	__ractx._ra45451bc2Step36()
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If33() {
	if __ractx._ra45451bc2Cond34() {
		__ractx._ra45451bc2Then35()
	}
}
