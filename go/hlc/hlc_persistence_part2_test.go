package hlc

import (
	"os"
	"time"
)

func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond18() bool {
	return __ractx.v8 != __ractx.v5
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIfInit19() {
	__ractx.v8 = __ractx.v7.Last()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep21() {
	__ractx.v0.Fatalf("Last() after restart = %v, want %v", __ractx.v8, __ractx.v5)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen20() {
	__ractx._ra3996bbeeStep21()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf17() {
	__ractx._ra3996bbeeIfInit19()
	if __ractx._ra3996bbeeCond18() {
		__ractx._ra3996bbeeThen20()
	}
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep22() {
	__ractx.v7.now = func() time.Time {
		return time.UnixMilli(1)
	}
	__ractx.v9 = __ractx.v7.Now()
	mustGreater(__ractx.v0, __ractx.v9, __ractx.v5, "the first Now after restart")
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond24() bool {
	return __ractx.v9.Wall != __ractx.v5.Wall || __ractx.v9.Counter != __ractx.v5.Counter+1
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep26() {
	__ractx.v0.Fatalf("first stamp after restart = %v, want Wall=%d Counter=%d",
		__ractx.v9, __ractx.v5.Wall, __ractx.v5.Counter+1)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen25() {
	__ractx._ra3996bbeeStep26()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf23() {
	if __ractx._ra3996bbeeCond24() {
		__ractx._ra3996bbeeThen25()
	}
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep27() {
	__ractx.v10, __ractx.v4 = os.ReadDir(__ractx.v1)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond29() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep31() {
	__ractx.v0.Fatalf("cannot read directory: %v", __ractx.v4)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen30() {
	__ractx._ra3996bbeeStep31()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf28() {
	if __ractx._ra3996bbeeCond29() {
		__ractx._ra3996bbeeThen30()
	}
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond33() bool {
	return len(__ractx.v10) != 1 || __ractx.v10[0].Name() != "hlc.json"
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep35() {
	__ractx.v11 = make([]string, 0, len(__ractx.v10))
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeRangeValue37() {
	__ractx.t14 = __ractx.v10
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep39() {
	__ractx.v11 = append(__ractx.v11, __ractx.v12.Name())
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeLoop38() {
	__ractx._ra3996bbeeStep39()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeRange36() {
	__ractx._ra3996bbeeRangeValue37()
	for _, __ractx.v12 = range __ractx.t14 {
		if _ra3996bbeeRunLoop(1, func() {
			__ractx._ra3996bbeeLoop38()
		}) {
			return
		}
	}
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep40() {
	__ractx.v0.Fatalf("the directory should contain only hlc.json, actual %v", __ractx.v11)
}
