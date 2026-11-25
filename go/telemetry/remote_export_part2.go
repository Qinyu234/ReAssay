package telemetry

import (
	"fmt"
	"io"
)

func (__ractx *_ra26d63d2aCtx) _ra26d63d2aThen13() {
	__ractx._ra26d63d2aStep14()
	{
		__ractx.t2 = __ractx.v4
		panic(_ra26d63d2aReturn)
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aIf11() {
	if __ractx._ra26d63d2aCond12() {
		__ractx._ra26d63d2aThen13()
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aRangeValue16() {
	__ractx.t15 = __ractx.v0.headers
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aRangeValue19() {
	__ractx.t16 = __ractx.v9
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep21() {
	__ractx.v7.Header.Add(__ractx.v8, __ractx.v10)
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aLoop20() {
	__ractx._ra26d63d2aStep21()
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aRange18() {
	__ractx._ra26d63d2aRangeValue19()
	for _, __ractx.v10 = range __ractx.t16 {
		if _ra26d63d2aRunLoop(2, func() {
			__ractx._ra26d63d2aLoop20()
		}) {
			return
		}
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aLoop17() {
	__ractx._ra26d63d2aRange18()
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aRange15() {
	__ractx._ra26d63d2aRangeValue16()
	for __ractx.v8, __ractx.v9 = range __ractx.t15 {
		if _ra26d63d2aRunLoop(1, func() {
			__ractx._ra26d63d2aLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep22() {
	__ractx.v7.Header.Set("Content-Type", "application/json")
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep23() {
	__ractx.v11, __ractx.v4 = __ractx.v0.client.Do(__ractx.v7)
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aCond25() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep27() {
	__ractx.v0.fail(fmt.Errorf("telemetry: OTLP export failed: %w", __ractx.v4))
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aThen26() {
	__ractx._ra26d63d2aStep27()
	{
		__ractx.t2 = __ractx.v4
		panic(_ra26d63d2aReturn)
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aIf24() {
	if __ractx._ra26d63d2aCond25() {
		__ractx._ra26d63d2aThen26()
	}
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aCond29() bool {
	return __ractx.v11.StatusCode < 200 || __ractx.v11.StatusCode >= 300
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep31() {
	__ractx.v12, _ = io.ReadAll(io.LimitReader(__ractx.v11.Body, maxRemoteErrorBody))
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep32() {
	__ractx.v13 = fmt.Errorf("telemetry: OTLP export returned %s: %s", __ractx.v11.Status, remoteSnippet(__ractx.v12))
}
func (__ractx *_ra26d63d2aCtx) _ra26d63d2aStep33() {
	__ractx.v0.fail(__ractx.v13)
}
