package main

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2IfInit29() {
	__ractx.v8 = run(__ractx.v1, 1, false, "", true)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step31() {
	__ractx.v0.Fatalf("-last: %v", __ractx.v8)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then30() {
	__ractx._ra2af0bad2Step31()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If27() {
	__ractx._ra2af0bad2IfInit29()
	if __ractx._ra2af0bad2Cond28() {
		__ractx._ra2af0bad2Then30()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step32() {
	__ractx.v9, __ractx.v3 = __ractx.v4.Records()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond34() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step36() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then35() {
	__ractx._ra2af0bad2Step36()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If33() {
	if __ractx._ra2af0bad2Cond34() {
		__ractx._ra2af0bad2Then35()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond38() bool {
	return len(__ractx.v9) != len(__ractx.v7)+1
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step40() {
	__ractx.v0.Fatalf("-last should record exactly one new undo: chain %d -> %d records", len(__ractx.v7), len(__ractx.v9))
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then39() {
	__ractx._ra2af0bad2Step40()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If37() {
	if __ractx._ra2af0bad2Cond38() {
		__ractx._ra2af0bad2Then39()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond42() bool {
	return __ractx.v10 == nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2IfInit43() {
	_, __ractx.v10 = os.Stat(filepath.Join(__ractx.v1, "b.txt"))
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step45() {
	__ractx.v0.Fatal("-last treated two undos as one group: b.txt came back")
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then44() {
	__ractx._ra2af0bad2Step45()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If41() {
	__ractx._ra2af0bad2IfInit43()
	if __ractx._ra2af0bad2Cond42() {
		__ractx._ra2af0bad2Then44()
		return
	} else {
		__ractx._ra2af0bad2Else46()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond48() bool {
	return !os.IsNotExist(__ractx.v10)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step50() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then49() {
	__ractx._ra2af0bad2Step50()
}
