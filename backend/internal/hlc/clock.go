package hlc

import (
	"fmt"
	"sync"
)

// Store persists the clock's upper bound.
//
// Implementations must be durable before returning nil from SaveBound: the whole
// point of the bound is that it survives a crash. LoadBound on a store that has
// never been written must return the zero Timestamp and a nil error.
type Store interface {
	// LoadBound returns the highest timestamp that this process may have already
	// issued in a previous run.
	LoadBound() (Timestamp, error)
	// SaveBound durably records bound as the new upper bound.
	SaveBound(bound Timestamp) error
}

// Clock is a single-writer hybrid logical clock.
//
// A Clock is safe for concurrent use; the mutex serialises Now and Recv because
// both read-modify-write the same last-issued timestamp. That mutex is the single
// piece of shared mutable state in this package, and it is justified by exactly
// that read-modify-write.
type Clock struct {
	mu    sync.Mutex
	store Store

	// last is the highest timestamp handed out (or loaded at Open).
	last Timestamp
	// horizon is the highest timestamp known to be durable. Any candidate
	// timestamp greater than horizon forces a SaveBound before it is served.
	horizon Timestamp
	// leaseMs pre-advances the persisted bound so a crash cannot lose the
	// guarantee; 0 means "persist the exact timestamp".
	leaseMs int64

	regressions uint64
	saves       uint64
}

// Option configures a Clock.
type Option func(*Clock)

// WithLeaseMs pre-advances the persisted upper bound by ms milliseconds.
//
// This trades a forward jump after every restart for far fewer store writes: with
// a 60s lease a crash can only "lose" up to 60s of wall time, never correctness.
// A negative value is ignored rather than treated as an error, because the only
// sane reading of a negative lease is "no lease".
func WithLeaseMs(ms int64) Option {
	return func(c *Clock) {
		if acceptLeaseMs(ms) {
			c.leaseMs = ms
		}
	}
}

// acceptLeaseMs reports whether an option argument is a legal lease length.
func acceptLeaseMs(ms int64) bool { return ms >= 0 }

// Open loads the persisted upper bound from store and returns a Clock that will
// never issue a timestamp at or below it.
//
// If store.LoadBound fails, Open fails: serving time without knowing the bound
// would defeat the guard.
func Open(store Store, opts ...Option) (*Clock, error) {
	if store == nil {
		return nil, fmt.Errorf("hlc: nil store")
	}
	bound, err := store.LoadBound()
	if err != nil {
		return nil, fmt.Errorf("hlc: load upper bound: %w", err)
	}
	if bound.WallMs < zeroTimestampWall {
		return nil, fmt.Errorf("hlc: persisted upper bound %s has a negative wall clock", bound)
	}
	c := &Clock{store: store, last: bound, horizon: bound}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// Now returns the timestamp for a local event observed at wallMs.
//
// The result is strictly greater than every timestamp this Clock has returned. If
// wallMs is behind the last issued timestamp the clock does not rewind: it issues
// last.WallMs with an incremented counter and counts a regression.
//
// The returned error is a store failure. When durability cannot be established the
// clock refuses to advance and returns the zero Timestamp, so a caller that
// ignores the error still cannot observe a timestamp that might be reused after a
// crash.
func (c *Clock) Now(wallMs int64) (Timestamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next, regressed := c.tick(wallMs)
	return c.commit(next, regressed)
}

// tick computes the next local timestamp without touching the store.
//
// This is the degenerate single-writer HLC from the research note:
// now = max(wall_ms, last.wall); counter = (now == last.wall) ? last.counter+1 : 0.
func (c *Clock) tick(wallMs int64) (next Timestamp, regressed bool) {
	switch {
	case wallMs > c.last.WallMs:
		// The physical clock advanced: start a fresh logical second.
		return Timestamp{WallMs: wallMs, Counter: 0}, false
	case wallMs == c.last.WallMs:
		// Same millisecond: consume a logical tick.
		return advance(c.last), false
	default:
		// SAFETY: the physical clock stepped backwards; logical dominance keeps
		// the output strictly increasing instead of rewinding.
		return advance(c.last), true
	}
}

// Recv merges a remote timestamp observed alongside a local wall reading and
// returns the timestamp for the receiving event.
//
// The result is strictly greater than the local clock's previous output and
// greater than or equal to remote.
func (c *Clock) Recv(remote Timestamp, wallMs int64) (Timestamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next, regressed := c.merge(remote, wallMs)
	return c.commit(next, regressed)
}

// merge computes the next timestamp from a remote reading without touching the
// store.
//
// The rule is the standard HLC receive step restricted to a single node:
// l' = max(l.wall, m.wall, wall); then the counter is chosen from whichever
// components realise that maximum, and the result is advanced by one. Keeping the
// three-way maximum in a variable lets the branch below be a plain comparison
// chain, which is what keeps this function under the complexity ceiling.
func (c *Clock) merge(remote Timestamp, wallMs int64) (next Timestamp, regressed bool) {
	local := c.last
	regressed = wallMs < local.WallMs

	maxWall := laterWall(local.WallMs, laterWall(remote.WallMs, wallMs))

	switch maxWall {
	case local.WallMs:
		return advance(withHigherCounter(local, remote, maxWall == remote.WallMs)), regressed
	case remote.WallMs:
		return advance(remote), regressed
	default:
		// The physical clock is ahead of both parties.
		return Timestamp{WallMs: maxWall, Counter: 0}, regressed
	}
}

// withHigherCounter returns a timestamp at wall whose counter is the larger of a
// and b, when b is known to sit at the same wall.
func withHigherCounter(a, b Timestamp, sameWall bool) Timestamp {
	if !sameWall {
		return a
	}
	if preferHigherCounter(a.Counter, b.Counter) {
		return Timestamp{WallMs: a.WallMs, Counter: b.Counter}
	}
	return a
}

// commit publishes next after making it durable and returns the served value.
func (c *Clock) commit(next Timestamp, regressed bool) (Timestamp, error) {
	// SAFETY: durability precedes publication. If the bound cannot be persisted,
	// the clock does not advance and the caller gets the zero Timestamp, so a
	// crash can never leave a served timestamp unrecorded.
	if err := c.ensureDurable(next); err != nil {
		return Timestamp{}, err
	}
	c.last = next
	if regressed {
		c.regressions++
	}
	return next, nil
}

// ensureDurable persists a new upper bound whenever next exceeds the horizon.
func (c *Clock) ensureDurable(next Timestamp) error {
	if !needPersistBound(next, c.horizon) {
		return nil
	}
	bound := c.leaseBound(next)
	if err := c.store.SaveBound(bound); err != nil {
		return fmt.Errorf("hlc: save upper bound: %w", err)
	}
	c.horizon = bound
	c.saves++
	return nil
}

// leaseBound returns the value to persist for next, extended by the lease when one
// is configured.
func (c *Clock) leaseBound(next Timestamp) Timestamp {
	if c.leaseMs <= 0 {
		return next
	}
	// The lease bound is the largest representable timestamp inside the window, so
	// any subsequently served value still compares below it and needs no extra
	// write.
	wall := leaseWallAfterAdd(next.WallMs, c.leaseMs)
	return Timestamp{WallMs: wall, Counter: MaxCounter}
}

// preferHigherCounter reports whether b strictly exceeds a at the same wall.
func preferHigherCounter(a, b uint32) bool { return b > a }

// needPersistBound reports whether next forces a new durable upper bound.
func needPersistBound(next, horizon Timestamp) bool { return next.Compare(horizon) > 0 }

// leaseWallAfterAdd extends wall by leaseMs inside representable range.
func leaseWallAfterAdd(wall, leaseMs int64) int64 {
	sum := wall + leaseMs
	// Signed overflow is the only way addition can leap past MaxWallMs.
	if sum < wall {
		return MaxWallMs
	}
	return sum
}

// Bound returns the highest timestamp that is guaranteed durable.
func (c *Clock) Bound() Timestamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.horizon
}

// Last returns the most recently served timestamp (or the loaded bound).
func (c *Clock) Last() Timestamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

// Regressions reports how many times the wall clock was observed behind the
// clock's last output. Each occurrence is also where a `clock_regression_ms`
// diagnostic span event belongs.
func (c *Clock) Regressions() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.regressions
}

// Saves reports how many times the upper bound was written to the Store.
func (c *Clock) Saves() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saves
}
