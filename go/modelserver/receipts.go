package modelserver

type beginOutcome struct {
	replay  *Receipt
	leader  bool
	pending *flight
}

func (s *Server) begin(sessionID, id, digest string) (beginOutcome, error) {
	key := receiptKey(sessionID, id)
	if outcome, ok := pendingOutcome(s.flights, key); ok {
		return outcome, nil
	}
	return s.beginFromReceipt(key, sessionID, id, digest)
}
func pendingOutcome(registry *flightRegistry, key string) (beginOutcome, bool) {
	pending, ok := registry.pending(key)
	if !ok {
		return beginOutcome{}, false
	}
	return beginOutcome{pending: pending}, true
}
func (s *Server) beginFromReceipt(key, sessionID, id, digest string) (beginOutcome, error) {
	replay, err := s.matchingReceipt(sessionID, id, digest)
	if err != nil || replay != nil {
		return beginOutcome{replay: replay}, err
	}
	pending, leader := s.flights.start(key)
	return beginOutcome{leader: leader, pending: pending}, nil
}
func (s *Server) matchingReceipt(sessionID, id, digest string) (result1 *Receipt, result2 error) {
	__ractx := &_ra3002e2a2Ctx{v0: s, v1: sessionID, v2: id, v3: digest}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra3002e2a2RecoverReturn(value)
	}()
	defer func() {
		_ra3002e2a2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3002e2a2Ctx struct {
	v0     *Server
	v1     string
	v2     string
	v3     string
	t4     *Receipt
	t5     error
	v6     *Receipt
	v7     bool
	v8     error
	defers []func()
}

func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2Step1() {
	__ractx.v6, __ractx.v7, __ractx.v8 = __ractx.v0.loadReceipt(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2Cond3() bool {
	return __ractx.v8 != nil || !__ractx.v7
}
func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2Then4() {
	{
		__ractx.t4, __ractx.t5 = nil, __ractx.v8
		panic(_ra3002e2a2Return)
	}
}
func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2If2() {
	if __ractx._ra3002e2a2Cond3() {
		__ractx._ra3002e2a2Then4()
	}
}
func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2Cond6() bool {
	return __ractx.v6.Digest != __ractx.v3
}
func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2Then7() {
	{
		__ractx.t4, __ractx.t5 = nil, fail(errConflict, "request id %s is already used for different content", __ractx.v2)
		panic(_ra3002e2a2Return)
	}
}
func (__ractx *_ra3002e2a2Ctx) _ra3002e2a2If5() {
	if __ractx._ra3002e2a2Cond6() {
		__ractx._ra3002e2a2Then7()
	}
}
func (__ractx *_ra3002e2a2Ctx) execute() {
	__ractx._ra3002e2a2Step1()
	__ractx._ra3002e2a2If2()
	__ractx._ra3002e2a2If5()
	{
		__ractx.t4, __ractx.t5 = __ractx.v6, nil
		panic(_ra3002e2a2Return)
	}
}
