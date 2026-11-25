package modelserver

import (
	"net/http"
	"time"
)

func sdkNow() time.Time {
	return time.Now()
}
func sdkSince(start time.Time) time.Duration {
	return time.Since(start)
}
func (s *Server) emit(w http.ResponseWriter, req ChatRequest, response ChatResponse, deltas []string) {
	__ractx := &_rab6cd4505Ctx{v0: s, v1: w, v2: req, v3: response, v4: deltas}
	defer func() {
		value := recover()
		_rab6cd4505RecoverReturn(value)
	}()
	defer func() {
		_rab6cd4505RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab6cd4505Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     ChatRequest
	v3     ChatResponse
	v4     []string
	v5     http.Flusher
	v6     string
	defers []func()
	t8     []string
}

func (__ractx *_rab6cd4505Ctx) _rab6cd4505Cond2() bool {
	return !__ractx.v2.Stream
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Step4() {
	writeJSON(__ractx.v1, http.StatusOK, __ractx.v3)
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Then3() {
	__ractx._rab6cd4505Step4()
	{
		panic(_rab6cd4505Return)
	}
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505If1() {
	if __ractx._rab6cd4505Cond2() {
		__ractx._rab6cd4505Then3()
	}
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Step5() {
	writeStreamHeader(__ractx.v1)
	__ractx.v5, _ = __ractx.v1.(http.Flusher)
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Cond7() bool {
	return len(__ractx.v4) == 0 && __ractx.v3.Text != ""
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Step9() {
	__ractx.v4 = []string{__ractx.v3.Text}
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Then8() {
	__ractx._rab6cd4505Step9()
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505If6() {
	if __ractx._rab6cd4505Cond7() {
		__ractx._rab6cd4505Then8()
	}
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505RangeValue11() {
	__ractx.t8 = __ractx.v4
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Step13() {
	writeEvent(__ractx.v1, map[string]any{"delta": __ractx.v6})
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Loop12() {
	__ractx._rab6cd4505Step13()
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Range10() {
	__ractx._rab6cd4505RangeValue11()
	for _, __ractx.v6 = range __ractx.t8 {
		if _rab6cd4505RunLoop(1, func() {
			__ractx._rab6cd4505Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Step14() {
	writeEvent(__ractx.v1, map[string]any{"done": true, "response": __ractx.v3})
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Cond16() bool {
	return __ractx.v5 != nil
}
