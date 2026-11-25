package hlc

import (
	"errors"
	"testing"
	"time"
)

func TestObserveRemoteAheadConfigurable(t *testing.T) {
	const wall = int64(1_700_000_000_000)

	newClock := func(t *testing.T) *Clock {
		t.Helper()
		c, err := NewWithOptions("node-local", "", Options{MaxRemoteAhead: time.Second})
		if err != nil {
			t.Fatalf("NewWithOptions failed: %v", err)
		}
		c.now = func() time.Time { return time.UnixMilli(wall) }
		return c
	}

	if _, err := newClock(t).Observe(Stamp{Wall: wall + 1000, Counter: 1, Node: "r"}); err != nil {
		t.Fatalf("a stamp within the configured bound (1000ms) should not fail: %v", err)
	}
	if _, err := newClock(t).Observe(Stamp{Wall: wall + 1001, Counter: 1, Node: "r"}); !errors.Is(err, ErrRemoteAhead) {
		t.Fatalf("error for exceeding the configured bound (1001ms) = %v, want ErrRemoteAhead", err)
	}

	c, err := NewWithOptions("node-local", "", Options{MaxRemoteAhead: -1})
	if err != nil {
		t.Fatalf("NewWithOptions failed: %v", err)
	}
	c.now = func() time.Time { return time.UnixMilli(wall) }
	if _, err := c.Observe(Stamp{Wall: wall + 24*60*60*1000, Counter: 1, Node: "r"}); err != nil {
		t.Fatalf("a negative bound should disable the check: %v", err)
	}
}
