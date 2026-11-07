package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A hybrid logical clock: physical time, carried forward by a counter when time
// does not move forward. A wall clock alone cannot promise that two readings are
// ordered — it steps backwards at NTP corrections, at leap seconds, and whenever
// a VM is restored — and an id that names a message must never go backwards.
//
// The pair (l, c) is strictly increasing: l is the largest physical nanosecond
// seen, c counts how many messages were stamped at that nanosecond. So an id
// stays close to wall time (it is readable, and within a counter tick of true)
// and stays ordered even when the clock does not.

type HLC struct {
	mu sync.Mutex
	l  int64
	c  uint32
}

// Next stamps a locally created message. pt is the wall clock in Unix
// nanoseconds; it enters as a lower bound, never as a reset.
func (h *HLC) Next(pt int64) (int64, uint32) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if pt > h.l {
		h.l, h.c = pt, 0
	} else {
		// Time stood still or went backwards: keep the largest physical reading
		// and count the message instead.
		h.c++
	}
	return h.l, h.c
}

// Observe folds a remote stamp in, so a message received from elsewhere cannot
// be ordered before messages this clock already issued.
func (h *HLC) Observe(remote int64, remoteCounter uint32, pt int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case pt > h.l && pt > remote:
		h.l, h.c = pt, 0
	case remote > h.l:
		h.l, h.c = remote, remoteCounter+1
	case remote == h.l:
		if h.c < remoteCounter {
			h.c = remoteCounter
		}
		h.c++
	default:
		h.c++
	}
}

// Peek reports the last stamp without advancing the clock.
func (h *HLC) Peek() (int64, uint32) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.l, h.c
}

// Seed restores the clock from a stamp already written to the log, so a restart
// cannot reissue an id that history already contains.
func (h *HLC) Seed(encoded string, pt int64) {
	if l, c, ok := ParseHLC(encoded); ok {
		h.Observe(l, c, pt)
	}
}

const (
	// hlcTimeLayout is fixed width, so ids sort and parse without ambiguity. UTC
	// is used deliberately: a local offset would make the string order disagree
	// with the instant whenever the offset changes.
	hlcTimeLayout = "2006-01-02T15:04:05.000000000Z07:00"
	// hlcSuffixLen is the "-0000" counter suffix.
	hlcSuffixLen = 5
)

// FormatHLC renders a stamp: full-resolution time, then the counter.
func FormatHLC(l int64, c uint32) string {
	return fmt.Sprintf("%s-%04d", time.Unix(0, l).UTC().Format(hlcTimeLayout), c)
}

// ParseHLC reads a stamp back. ok is false for anything that is not one of ours,
// such as a composed step id ("run-s2"), which is named by its parent instead.
func ParseHLC(encoded string) (int64, uint32, bool) {
	if len(encoded) <= hlcSuffixLen || encoded[len(encoded)-hlcSuffixLen] != '-' {
		return 0, 0, false
	}
	counter, err := strconv.ParseUint(encoded[len(encoded)-hlcSuffixLen+1:], 10, 32)
	if err != nil {
		return 0, 0, false
	}
	at, err := time.Parse(hlcTimeLayout, encoded[:len(encoded)-hlcSuffixLen])
	if err != nil {
		return 0, 0, false
	}
	return at.UnixNano(), uint32(counter), true
}

// CompareHLC orders two stamps. It exists so callers never compare the strings:
// that works for one offset and fails the moment the encoding changes.
func CompareHLC(a, b string) int {
	al, ac, aok := ParseHLC(a)
	bl, bc, bok := ParseHLC(b)
	switch {
	case !aok || !bok:
		return strings.Compare(a, b)
	case al != bl:
		if al < bl {
			return -1
		}
		return 1
	case ac != bc:
		if ac < bc {
			return -1
		}
		return 1
	}
	return 0
}
