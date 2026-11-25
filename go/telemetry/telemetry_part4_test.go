package telemetry

import (
	"path/filepath"
	"strconv"
	"strings"
)

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen5() {
	__ractx._ra6dec83bcStep6()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf3() {
	if __ractx._ra6dec83bcCond4() {
		__ractx._ra6dec83bcThen5()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep7() {
	__ractx.v4 = __ractx.v2.Path()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond9() bool {
	return __ractx.v5 != __ractx.v6
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit10() {
	__ractx.v5, __ractx.v6 = filepath.Dir(__ractx.v4), filepath.Join(__ractx.v1, "traces")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep12() {
	__ractx.v0.Fatalf("Path directory = %q, want %q", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen11() {
	__ractx._ra6dec83bcStep12()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf8() {
	__ractx._ra6dec83bcIfInit10()
	if __ractx._ra6dec83bcCond9() {
		__ractx._ra6dec83bcThen11()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep13() {
	__ractx.v7 = filepath.Base(__ractx.v4)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond15() bool {
	return !strings.HasSuffix(__ractx.v7, ".jsonl")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep17() {
	__ractx.v0.Fatalf("Path suffix = %q, want .jsonl", __ractx.v7)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen16() {
	__ractx._ra6dec83bcStep17()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf14() {
	if __ractx._ra6dec83bcCond15() {
		__ractx._ra6dec83bcThen16()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep18() {
	__ractx.v8 = strings.Split(strings.TrimSuffix(__ractx.v7, ".jsonl"), "-")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond20() bool {
	return len(__ractx.v8) != 2
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep22() {
	__ractx.v0.Fatalf("Path filename = %q, want <pid>-<startUnixNano>.jsonl", __ractx.v7)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen21() {
	__ractx._ra6dec83bcStep22()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf19() {
	if __ractx._ra6dec83bcCond20() {
		__ractx._ra6dec83bcThen21()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcRangeValue24() {
	__ractx.t36 = __ractx.v8
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond27() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit28() {
	_, __ractx.v10 = strconv.ParseInt(__ractx.v9, 10, 64)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep30() {
	__ractx.v0.Fatalf("Path filename segment %q is invalid: %v", __ractx.v9, __ractx.v10)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen29() {
	__ractx._ra6dec83bcStep30()
}
