package telemetry

import "encoding/json"

func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIf17() {
	if __ractx._ra77b0c0dcCond18() {
		__ractx._ra77b0c0dcThen19()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCond22() bool {
	return __ractx.v6 != ""
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIfInit23() {
	__ractx.v6 = langfuseUsageDetails(__ractx.v1)
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep25() {
	__ractx.v3["langfuse.observation.usage_details"] = __ractx.v6
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcThen24() {
	__ractx._ra77b0c0dcStep25()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIf21() {
	__ractx._ra77b0c0dcIfInit23()
	if __ractx._ra77b0c0dcCond22() {
		__ractx._ra77b0c0dcThen24()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCaseBody15() {
	__ractx._ra77b0c0dcStep16()
	__ractx._ra77b0c0dcIf17()
	__ractx._ra77b0c0dcIf21()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCase26() bool {
	return __ractx.t11 == "tool.execute"
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep28() {
	__ractx.v3["langfuse.observation.type"] = "tool"
	__ractx.v7 = firstNonEmpty(__ractx.v1["tool.name"], __ractx.v1["tool"])
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCond30() bool {
	return __ractx.v7 != ""
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCond33() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIfInit34() {
	__ractx.v8, __ractx.v9 = json.Marshal(map[string]string{"tool": __ractx.v7})
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep36() {
	__ractx.v3["langfuse.observation.input"] = string(__ractx.v8)
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcThen35() {
	__ractx._ra77b0c0dcStep36()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIf32() {
	__ractx._ra77b0c0dcIfInit34()
	if __ractx._ra77b0c0dcCond33() {
		__ractx._ra77b0c0dcThen35()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcThen31() {
	__ractx._ra77b0c0dcIf32()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIf29() {
	if __ractx._ra77b0c0dcCond30() {
		__ractx._ra77b0c0dcThen31()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCaseBody27() {
	__ractx._ra77b0c0dcStep28()
	__ractx._ra77b0c0dcIf29()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep38() {
	__ractx.v3["langfuse.observation.type"] = "span"
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcSwitchDefault37() {
	__ractx._ra77b0c0dcStep38()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCase39() {
	if __ractx._ra77b0c0dcCase26() {
		__ractx._ra77b0c0dcCaseBody27()
		return
	} else {
		__ractx._ra77b0c0dcSwitchDefault37()
	}
}
