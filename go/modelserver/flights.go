package modelserver

import (
	"context"
	"sync"
)

type flight struct {
	done    chan struct{}
	receipt *Receipt
	err     error
}

type flightRegistry struct {
	mu      sync.Mutex
	gates   map[string]chan struct{}
	flights map[string]*flight
}

func newFlightRegistry() *flightRegistry {
	return &flightRegistry{gates: map[string]chan struct{}{}, flights: map[string]*flight{}}
}

func (f *flightRegistry) pending(key string) (*flight, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	pending, ok := f.flights[key]
	return pending, ok
}

func (f *flightRegistry) start(key string) (*flight, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pending, ok := f.flights[key]; ok {
		return pending, false
	}
	pending := &flight{done: make(chan struct{})}
	f.flights[key] = pending
	return pending, true
}

func (f *flightRegistry) finish(key string, pending *flight, receipt *Receipt, err error) {
	pending.receipt, pending.err = receipt, err
	f.mu.Lock()
	delete(f.flights, key)
	f.mu.Unlock()
	close(pending.done)
}

func (f *flightRegistry) running() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.flights)
}

func (f *flightRegistry) seatsInUse() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	inUse := 0
	for _, gate := range f.gates {
		inUse += len(gate)
	}
	return inUse
}

func waitFlight(ctx context.Context, pending *flight) (*Receipt, error) {
	select {
	case <-pending.done:
		return pending.receipt, pending.err
	case <-ctx.Done():
		return nil, wrapFail(errTimeout, ctx.Err(), "timed out waiting for an identical request")
	}
}
