package executor

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra568e53fbCtx) _ra568e53fbCond19() bool {
	return __ractx.v7.Denied
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep21() {
	__ractx.v0.Fatalf("plan was denied: %+v", __ractx.v7)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen20() {
	__ractx._ra568e53fbStep21()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf18() {
	if __ractx._ra568e53fbCond19() {
		__ractx._ra568e53fbThen20()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond23() bool {
	return __ractx.v8.ExitCode != 0
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep25() {
	__ractx.v0.Fatalf("execution failed: %+v", __ractx.v8)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen24() {
	__ractx._ra568e53fbStep25()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf22() {
	if __ractx._ra568e53fbCond23() {
		__ractx._ra568e53fbThen24()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond27() bool {
	return __ractx.v8.Seq == 0
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep29() {
	__ractx.v0.Fatalf("write has no chain sequence number: %+v", __ractx.v8)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen28() {
	__ractx._ra568e53fbStep29()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf26() {
	if __ractx._ra568e53fbCond27() {
		__ractx._ra568e53fbThen28()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep30() {
	__ractx.v9, __ractx.v4 = os.ReadFile(filepath.Join(__ractx.v1, "a.txt"))
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond32() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep34() {
	__ractx.v0.Fatalf("read file: %v", __ractx.v4)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen33() {
	__ractx._ra568e53fbStep34()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf31() {
	if __ractx._ra568e53fbCond32() {
		__ractx._ra568e53fbThen33()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond36() bool {
	return string(__ractx.v9) != "two\n"
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep38() {
	__ractx.v0.Fatalf("a.txt = %q", __ractx.v9)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen37() {
	__ractx._ra568e53fbStep38()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf35() {
	if __ractx._ra568e53fbCond36() {
		__ractx._ra568e53fbThen37()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep39() {
	__ractx.v10, __ractx.v4 = __ractx.v3.Chain().Records()
}
