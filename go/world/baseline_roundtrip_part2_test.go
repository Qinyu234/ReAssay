package world

import (
	"os"
	"path/filepath"
	"strings"
)

func (__ractx *_ra148241e9Ctx) _ra148241e9Cond19() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step21() {
	__ractx.v0.Fatalf("SaveBaseline: %v", __ractx.v5)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then20() {
	__ractx._ra148241e9Step21()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If18() {
	if __ractx._ra148241e9Cond19() {
		__ractx._ra148241e9Then20()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond23() bool {
	return __ractx.v6 <= 0
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step25() {
	__ractx.v0.Fatalf("time = %d, want positive Unix milliseconds", __ractx.v6)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then24() {
	__ractx._ra148241e9Step25()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If22() {
	if __ractx._ra148241e9Cond23() {
		__ractx._ra148241e9Then24()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step26() {
	__ractx.v7, __ractx.v5 = os.ReadFile(filepath.Join(__ractx.v1.State(), "baseline.json"))
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond28() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step30() {
	__ractx.v0.Fatalf("baseline.json does not exist: %v", __ractx.v5)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then29() {
	__ractx._ra148241e9Step30()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If27() {
	if __ractx._ra148241e9Cond28() {
		__ractx._ra148241e9Then29()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond32() bool {
	return !strings.Contains(string(__ractx.v7), `"files"`) || strings.Contains(string(__ractx.v7), `"Files"`)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step34() {
	__ractx.v0.Fatalf("baseline.json has wrong field names: %s", __ractx.v7)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then33() {
	__ractx._ra148241e9Step34()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If31() {
	if __ractx._ra148241e9Cond32() {
		__ractx._ra148241e9Then33()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step35() {
	__ractx.v8, __ractx.v9, __ractx.v10, __ractx.v5 = __ractx.v1.LoadBaseline()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond37() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step39() {
	__ractx.v0.Fatalf("LoadBaseline: %v", __ractx.v5)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then38() {
	__ractx._ra148241e9Step39()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If36() {
	if __ractx._ra148241e9Cond37() {
		__ractx._ra148241e9Then38()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond41() bool {
	return !__ractx.v10
}
