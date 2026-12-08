package hlc

import (
	"fmt"
	"sync"
)

type Store interface {
	LoadBound() (Timestamp, error)

	SaveBound(bound Timestamp) error
}

type Clock struct {
	mu    sync.Mutex
	store Store

	last Timestamp

	horizon Timestamp

	leaseMs int64

	regressions uint64
	saves       uint64
}

type Option func(*Clock)

func WithLeaseMs(ms int64) Option {
	return func(c *Clock) {
		if acceptLeaseMs(ms) {
			c.leaseMs = ms
		}
	}
}

func acceptLeaseMs(ms int64) bool { return ms >= 0 }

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

func (c *Clock) Now(wallMs int64) (Timestamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next, regressed := c.tick(wallMs)
	return c.commit(next, regressed)
}

func (c *Clock) tick(wallMs int64) (next Timestamp, regressed bool) {
	switch {
	case wallMs > c.last.WallMs:

		return Timestamp{WallMs: wallMs, Counter: 0}, false
	case wallMs == c.last.WallMs:

		return advance(c.last), false
	default:
		// SAFETY: the physical clock stepped backwards; logical dominance keeps

		return advance(c.last), true
	}
}

func (c *Clock) Recv(remote Timestamp, wallMs int64) (Timestamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next, regressed := c.merge(remote, wallMs)
	return c.commit(next, regressed)
}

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

		return Timestamp{WallMs: maxWall, Counter: 0}, regressed
	}
}

func withHigherCounter(a, b Timestamp, sameWall bool) Timestamp {
	if !sameWall {
		return a
	}
	if preferHigherCounter(a.Counter, b.Counter) {
		return Timestamp{WallMs: a.WallMs, Counter: b.Counter}
	}
	return a
}

func (c *Clock) commit(next Timestamp, regressed bool) (Timestamp, error) {
	// SAFETY: durability precedes publication. If the bound cannot be persisted,

	if err := c.ensureDurable(next); err != nil {
		return Timestamp{}, err
	}
	c.last = next
	if regressed {
		c.regressions++
	}
	return next, nil
}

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

func (c *Clock) leaseBound(next Timestamp) Timestamp {
	if c.leaseMs <= 0 {
		return next
	}

	wall := leaseWallAfterAdd(next.WallMs, c.leaseMs)
	return Timestamp{WallMs: wall, Counter: MaxCounter}
}

func preferHigherCounter(a, b uint32) bool { return b > a }

func needPersistBound(next, horizon Timestamp) bool { return next.Compare(horizon) > 0 }

func leaseWallAfterAdd(wall, leaseMs int64) int64 {
	sum := wall + leaseMs

	if sum < wall {
		return MaxWallMs
	}
	return sum
}

func (c *Clock) Bound() Timestamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.horizon
}

func (c *Clock) Last() Timestamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

func (c *Clock) Regressions() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.regressions
}

func (c *Clock) Saves() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saves
}
