package modelserver

import (
	"fmt"
	"net/http"
	"reassay/telemetry"
)

func (__ractx *_racd27a7bdCtx) _racd27a7bdCond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen15() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("modelserver: failed to build request: %w", __ractx.v6)
		panic(_racd27a7bdReturn)
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf13() {
	if __ractx._racd27a7bdCond14() {
		__ractx._racd27a7bdThen15()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep16() {
	__ractx.v8.Header.Set("Content-Type", "application/json")
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond18() bool {
	return __ractx.v0.Token != ""
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep20() {
	__ractx.v8.Header.Set("Authorization", "Bearer "+__ractx.v0.Token)
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen19() {
	__ractx._racd27a7bdStep20()
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf17() {
	if __ractx._racd27a7bdCond18() {
		__ractx._racd27a7bdThen19()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond22() bool {
	return __ractx.v9 != ""
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIfInit23() {
	__ractx.v9 = telemetry.SessionID(__ractx.v1)
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep25() {
	__ractx.v8.Header.Set("X-ReAssay-Session", __ractx.v9)
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen24() {
	__ractx._racd27a7bdStep25()
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf21() {
	__ractx._racd27a7bdIfInit23()
	if __ractx._racd27a7bdCond22() {
		__ractx._racd27a7bdThen24()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep26() {
	telemetry.From(__ractx.v1).Inject(__ractx.v1, __ractx.v8.Header)
	__ractx.v10 = __ractx.v0.HTTP
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond28() bool {
	return __ractx.v10 == nil
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep30() {
	__ractx.v10 = http.DefaultClient
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen29() {
	__ractx._racd27a7bdStep30()
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf27() {
	if __ractx._racd27a7bdCond28() {
		__ractx._racd27a7bdThen29()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep31() {
	__ractx.v11, __ractx.v6 = __ractx.v10.Do(__ractx.v8)
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond33() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen34() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("modelserver: call to %s failed: %w", __ractx.v7, __ractx.v6)
		panic(_racd27a7bdReturn)
	}
}
