package modelserver

import "net/http"

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "/v1/health accepts GET only")
		return
	}
	total, err := s.usage.count()
	if err != nil {
		writeServiceError(w, wrapFail(errInternal, err, "failed to read usage ledger"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true,
		"seats": s.seats, "in_use": s.flights.seatsInUse(), "running": s.flights.running(), "requests": total})
}
func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra870355d3Ctx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra870355d3RecoverReturn(value)
	}()
	defer func() {
		_ra870355d3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra870355d3Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     []UsageLine
	v4     error
	v5     int
	defers []func()
}

func (__ractx *_ra870355d3Ctx) _ra870355d3Cond2() bool {
	return !__ractx.v0.require(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Then3() {
	{
		panic(_ra870355d3Return)
	}
}
func (__ractx *_ra870355d3Ctx) _ra870355d3If1() {
	if __ractx._ra870355d3Cond2() {
		__ractx._ra870355d3Then3()
	}
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Step4() {
	__ractx.v3, __ractx.v4 = __ractx.v0.usage.tail(20)
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Step8() {
	writeServiceError(__ractx.v1, wrapFail(errInternal, __ractx.v4, "failed to read usage ledger"))
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Then7() {
	__ractx._ra870355d3Step8()
	{
		panic(_ra870355d3Return)
	}
}
func (__ractx *_ra870355d3Ctx) _ra870355d3If5() {
	if __ractx._ra870355d3Cond6() {
		__ractx._ra870355d3Then7()
	}
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Step9() {
	__ractx.v5, __ractx.v4 = __ractx.v0.usage.count()
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Step13() {
	writeServiceError(__ractx.v1, wrapFail(errInternal, __ractx.v4, "failed to read usage ledger"))
}
func (__ractx *_ra870355d3Ctx) _ra870355d3Then12() {
	__ractx._ra870355d3Step13()
	{
		panic(_ra870355d3Return)
	}
}
func (__ractx *_ra870355d3Ctx) _ra870355d3If10() {
	if __ractx._ra870355d3Cond11() {
		__ractx._ra870355d3Then12()
	}
}
