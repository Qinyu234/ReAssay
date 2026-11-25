package llm

import "strings"

func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep22() {
	__ractx.v7 = []string{}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbRangeValue24() {
	__ractx.t11 = __ractx.v6["contents"].([]any)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep26() {
	__ractx.v7 = append(__ractx.v7, __ractx.v8.(map[string]any)["role"].(string))
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbLoop25() {
	__ractx._ra1d21d0fbStep26()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbRange23() {
	__ractx._ra1d21d0fbRangeValue24()
	for _, __ractx.v8 = range __ractx.t11 {
		if _ra1d21d0fbRunLoop(1, func() {
			__ractx._ra1d21d0fbLoop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond28() bool {
	return strings.Join(__ractx.v7, ",") != "user,model,user"
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep30() {
	__ractx.v0.Fatalf("role mapping is wrong: %v", __ractx.v7)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen29() {
	__ractx._ra1d21d0fbStep30()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf27() {
	if __ractx._ra1d21d0fbCond28() {
		__ractx._ra1d21d0fbThen29()
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep31() {
	__ractx.v9 = __ractx.v6["generationConfig"].(map[string]any)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond33() bool {
	return __ractx.v9["maxOutputTokens"].(float64) != 256 || __ractx.v9["temperature"].(float64) != 0.2
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep35() {
	__ractx.v0.Fatalf("generation parameters are wrong: %v", __ractx.v9)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen34() {
	__ractx._ra1d21d0fbStep35()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf32() {
	if __ractx._ra1d21d0fbCond33() {
		__ractx._ra1d21d0fbThen34()
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond37() bool {
	return __ractx.v4.Usage.Input != 36 || __ractx.v4.Usage.CacheRead != 64
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep39() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v4.Usage)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen38() {
	__ractx._ra1d21d0fbStep39()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf36() {
	if __ractx._ra1d21d0fbCond37() {
		__ractx._ra1d21d0fbThen38()
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond41() bool {
	return __ractx.v4.Usage.Output != 7 || __ractx.v4.Usage.Reasoning != 2
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep43() {
	__ractx.v0.Fatalf("Gemini output should include reasoning and report it separately: %+v", __ractx.v4.Usage)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen42() {
	__ractx._ra1d21d0fbStep43()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf40() {
	if __ractx._ra1d21d0fbCond41() {
		__ractx._ra1d21d0fbThen42()
	}
}
