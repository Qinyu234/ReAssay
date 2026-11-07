package main

import (
	"errors"
	"fmt"
)

// The journal is the message store. This file names the delivery states a broker
// needs — derived from the log, never stored beside it.
//
// The vocabulary is AMQP 0-9-1 / JMS, because operators already know it:
//
//	published    a `command` record: the instruction entered the log
//	queued       published, and no attempt has been taken yet
//	in flight    an attempt is open: the last record is `permit` or `fail`
//	settled      a terminal record: `ok` (ack), `deny` (rejected), `closed` (dead letter)
//	redelivery   another attempt under the same call id, counted by `attempt`
//	dead letter  `closed` with the code that stopped it
//
// What a broker calls a visibility timeout this kernel does not have: it has no
// connection to lose, so it cannot tell "the consumer is slow" from "the consumer
// is gone". The honest answer is to report the in-flight set and let a person (or
// the next broker) settle it with Abandon, rather than invent a liveness detector
// out of timestamps. Auto-settling on open would need an exclusive writer lock per
// state root; until that exists, an automatic sweep could close a call another
// process is still running.
//
// Nothing here is stored. A stored delivery counter could disagree with the records
// that produced it, and then there would be no way to tell which one was right —
// the same reason quota and tombstones are folds.

// DeliveryState is where one accepted instruction stands.
type DeliveryState string

const (
	// DeliveryQueued: accepted, never attempted.
	DeliveryQueued DeliveryState = "queued"
	// DeliveryInflight: an attempt started and nothing concluded it.
	DeliveryInflight DeliveryState = "in_flight"
	// DeliverySettled: a terminal record exists, so no further record is expected.
	DeliverySettled DeliveryState = "settled"
)

// deliveryState reads the state off the attempt chain, because the chain is the
// only record of delivery there is.
func deliveryState(attempts []CallRecord) DeliveryState {
	if len(attempts) == 0 {
		return DeliveryQueued
	}
	if attempts[len(attempts)-1].Terminal() {
		return DeliverySettled
	}
	return DeliveryInflight
}

// Pending is the pool narrowed to what has not settled: queued plus in flight.
// A broker would call this the consumer lag plus the unacked set; here both are
// the same query, because both are "no terminal record yet".
func (j *Journal) Pending() []PoolEntry {
	pool := j.Pool()
	out := make([]PoolEntry, 0, 4)
	for _, entry := range pool {
		if entry.State != DeliverySettled {
			out = append(out, entry)
		}
	}
	return out
}

// ErrNotPending means the delivery is already settled, or was never accepted.
// Settling it again would add a second conclusion to one call, which would make
// "how did this end" ambiguous.
var ErrNotPending = errors.New("not_pending")

// Abandon settles a delivery the consumer will not conclude — the dead-letter
// action of a broker. It writes the terminal record the retry loop would have
// written, with a code that says what happened: the attempt was left open by a
// process that is gone.
//
// It is deliberately not automatic. Nothing in the log says whether the consumer
// is dead or slow, so a person or the next broker decides, and the decision is
// recorded like any other conclusion.
func (s *Server) Abandon(callID, reason string) error {
	return s.mutate(func() error {
		var target *PoolEntry
		for _, entry := range s.Journal.Pending() {
			if entry.CallID == callID {
				found := entry
				target = &found
				break
			}
		}
		if target == nil {
			return fmt.Errorf("%w: %q is settled or was never accepted", ErrNotPending, callID)
		}

		record := CallRecord{
			V: FormatVersion, Kind: KindCall,
			CallID: callID, Attempt: len(target.Attempts) + 1,
			User: "broker", Effect: EffectClosed, Code: CodeInterrupted,
			At: s.Now(),
		}
		// Keep the call's identity: an abandoned call is still that call, and the
		// only thing that changed is that it will never conclude on its own.
		if command := target.Command; command != nil {
			record.Run = command.Run
			record.Step = command.Step
			record.TraceID = command.TraceID
			record.ParentID = command.ParentID
			record.User = command.User
			record.Capability = command.Capability
			record.Manifest = command.Manifest
			record.Paths = command.Paths
		}
		if reason == "" {
			record.Detail = "abandoned by the broker: the attempt was left open"
		} else {
			record.Detail = "abandoned by the broker: " + reason
		}
		return s.Journal.Append(record)
	})
}
