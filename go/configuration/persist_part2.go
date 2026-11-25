package configuration

import (
	"fmt"
	"os"
	"path/filepath"
)

func (__ractx *_ra441a84ecCtx) _ra441a84ecCond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen14() {
	{
		__ractx.t1 = fmt.Errorf("configuration: encode store: %w", __ractx.v8)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf12() {
	if __ractx._ra441a84ecCond13() {
		__ractx._ra441a84ecThen14()
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep15() {
	__ractx.v7 = append(__ractx.v7, '\n')
	__ractx.v9 = filepath.Dir(__ractx.v0.path)
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep16() {
	__ractx.v10, __ractx.v8 = os.CreateTemp(__ractx.v9, ".configurations-*.tmp")
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecCond18() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen19() {
	{
		__ractx.t1 = fmt.Errorf("configuration: create temp file: %w", __ractx.v8)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf17() {
	if __ractx._ra441a84ecCond18() {
		__ractx._ra441a84ecThen19()
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep20() {
	__ractx.v11 = __ractx.v10.Name()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecCond22() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIfInit23() {
	__ractx.v12 = __ractx.v10.Chmod(0o600)
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep25() {
	__ractx.v10.Close()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen24() {
	__ractx._ra441a84ecStep25()
	{
		__ractx.t1 = fmt.Errorf("configuration: set temp file mode: %w", __ractx.v12)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf21() {
	__ractx._ra441a84ecIfInit23()
	if __ractx._ra441a84ecCond22() {
		__ractx._ra441a84ecThen24()
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecCond27() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIfInit28() {
	_, __ractx.v13 = __ractx.v10.Write(__ractx.v7)
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep30() {
	__ractx.v10.Close()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen29() {
	__ractx._ra441a84ecStep30()
	{
		__ractx.t1 = fmt.Errorf("configuration: write temp file: %w", __ractx.v13)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf26() {
	__ractx._ra441a84ecIfInit28()
	if __ractx._ra441a84ecCond27() {
		__ractx._ra441a84ecThen29()
	}
}
