package modelserver

import "net/http"

func _raf1a530daAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) bindEndpoint(req *ChatRequest) error {
	client, endpoint, err := s.endpoints.bind(req.Provider)
	if err != nil {
		return err
	}
	req.client, req.endpoint = client, endpoint
	return nil
}
func (s *Server) serveChat(w http.ResponseWriter, r *http.Request, req ChatRequest) {
	__ractx := &_ra44162079Ctx{v0: s, v1: w, v2: r, v3: req}
	defer func() {
		value := recover()
		_ra44162079RecoverReturn(value)
	}()
	defer func() {
		_ra44162079RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra44162079Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     ChatRequest
	v4     string
	v5     beginOutcome
	v6     error
	v7     ChatResponse
	v8     *Receipt
	v9     error
	v10    ChatResponse
	defers []func()
}

func (__ractx *_ra44162079Ctx) _ra44162079Step1() {
	__ractx.v4 = requestDigest(__ractx.v3)
}
func (__ractx *_ra44162079Ctx) _ra44162079Step2() {
	__ractx.v5, __ractx.v6 = __ractx.v0.begin("", __ractx.v3.ID, __ractx.v4)
}
func (__ractx *_ra44162079Ctx) _ra44162079Cond4() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra44162079Ctx) _ra44162079Step6() {
	writeServiceError(__ractx.v1, __ractx.v6)
}
func (__ractx *_ra44162079Ctx) _ra44162079Then5() {
	__ractx._ra44162079Step6()
	{
		panic(_ra44162079Return)
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079If3() {
	if __ractx._ra44162079Cond4() {
		__ractx._ra44162079Then5()
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079Cond8() bool {
	return __ractx.v5.replay != nil
}
func (__ractx *_ra44162079Ctx) _ra44162079Step10() {
	__ractx.v7 = __ractx.v5.replay.Response
}
func (__ractx *_ra44162079Ctx) _ra44162079Step11() {
	__ractx.v7.Replayed = true
}
func (__ractx *_ra44162079Ctx) _ra44162079Step12() {
	__ractx.v0.emit(__ractx.v1, __ractx.v3, __ractx.v7, __ractx.v5.replay.Deltas)
}
func (__ractx *_ra44162079Ctx) _ra44162079Then9() {
	__ractx._ra44162079Step10()
	__ractx._ra44162079Step11()
	__ractx._ra44162079Step12()
	{
		panic(_ra44162079Return)
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079If7() {
	if __ractx._ra44162079Cond8() {
		__ractx._ra44162079Then9()
	}
}
