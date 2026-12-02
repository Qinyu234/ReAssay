// Package hlc implements the hybrid logical clock described in
// docs/research/storage_history.md item 8 ("HLC verdict: keep bespoke ~200 LoC,
// copy the cockroachdb/hlc ALGORITHM + persisted-upper-bound guard, drop
// wait-out-max-offset-at-startup").
//
// # What is copied from Cockroach, and what is deliberately not
//
// Copied: the (wall_ms, counter) pair, the "logical dominance" update rule, and
// the idea of persisting an upper bound so a clock that steps backwards across a
// restart cannot re-issue a timestamp that was already handed out.
//
// Not copied: Cockroach's ensureClockMonotonicity, which *waits out* the maximum
// clock offset at process startup before serving requests. ReAssay is a
// local-first desktop application; stalling the UI on every cold start is not
// acceptable. We replace the wait with a persisted upper bound plus an explicit
// policy.
//
// # Units
//
// Wall time is in MILLISECONDS (hlc_wall_ms INTEGER in the schema) and the
// counter is uint32 (hlc_counter). Cockroach uses nanoseconds with an int32
// logical field; every call site there would need a unit conversion, which is one
// of the reasons a vendored copy was rejected.
//
// # Time is injected, never read from the OS
//
// This package never calls time.Now. Every entry point takes the wall reading as
// an int64 parameter:
//
//	Now(wallMs int64)
//	Recv(remote Timestamp, wallMs int64)
//
// That is what makes the clock deterministic, replayable and fuzzable: the fuzz
// targets drive arbitrary wall sequences through it, and a crash reproduction
// replays exactly. The caller owns the physical clock.
//
// # The policy when the OS clock jumps backwards
//
// Never rewind. If the wall clock reads earlier than the last issued timestamp, we
// keep issuing (last.WallMs, counter++) and record the event as a diagnostic
// (Regressions()). Correctness of uniqueness therefore depends only on the
// UNIQUE(hlc_wall_ms, hlc_counter) constraint in SQLite plus the retry loop next
// to BEGIN IMMEDIATE -- not on the OS clock being monotonic.
//
// # File layout
//
//	timestamp.go  Timestamp, ordering, text encoding
//	clock.go      Clock, Now, Recv, the durability guard
//	store.go      MemoryStore and FileStore
package hlc
