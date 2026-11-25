package modelserver

import "context"

func _ra689ea89fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra689ea89fLoop)
	if !_ra689ea89fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra689ea89fLoopMatches(signal _ra689ea89fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra689ea89fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra689ea89fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) gateFor(provider string) chan struct{} {
	s.flights.mu.Lock()
	defer s.flights.mu.Unlock()
	gate, ok := s.flights.gates[provider]
	if !ok {
		gate = make(chan struct{}, s.seats)
		s.flights.gates[provider] = gate
	}
	return gate
}
func (s *Server) takeSeat(ctx context.Context, provider string) (func(), error) {
	gate := s.gateFor(provider)
	select {
	case gate <- struct{}{}:
		return func() {
			<-gate
		}, nil
	case <-ctx.Done():
		return nil, wrapFail(errTimeout, ctx.Err(), "timed out waiting for a provider seat")
	}
}
