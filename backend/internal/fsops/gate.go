package fsops

import "context"

// Tier is the operator's reversibility/externality class from
// docs/filesystem.md §4. It is a property of the operator, not of the call, so
// it is a constant per method rather than an argument.
type Tier uint8

const (
	// Tier0 is pure read and filters: enabled by default, lock-free.
	Tier0 Tier = 0
	// Tier1 is compensable filesystem writes: opt-in, CAS-rollback.
	Tier1 Tier = 1
	// Tier2 is snapshot-boundary reversible toolchains and batch mutations.
	Tier2 Tier = 2
	// Tier3 is irreversible and external: no fabricated undo.
	Tier3 Tier = 3
)

// Action is what the Gate authorises. The distinction matters because the
// private-workspace taint rule fires on reads only, and the write rules are a
// separate (no-write-down) lattice.
type Action uint8

const (
	// ActionRead is a content or listing read.
	ActionRead Action = iota + 1
	// ActionWrite is any host mutation.
	ActionWrite
)

func (a Action) String() string {
	switch a {
	case ActionRead:
		return "read"
	case ActionWrite:
		return "write"
	default:
		return "invalid"
	}
}

// Gate is the authority and taint boundary. It is the only place that knows
// about principals, workspace scopes, private-ness and grants; operators only
// know that no byte may escape before it has approved.
//
// # Ordering obligation (docs/authority.md §2 "Synchronous Pre-Read Monotonic
// Taint")
//
// CheckRead MUST perform the private-workspace taint commit synchronously --
// a SQLite write that sets sessions.tainted_private := 1 and
// context_streams.tainted_private := 1 -- before it returns nil. It may not
// defer the commit to a later batch, because the operator's very next act is to
// hand bytes to the caller. The operator guarantees the other half of the
// bargain: it calls CheckRead before the first Root.Open of a content read, and
// it never buffers bytes from a call that has not returned nil.
//
// Two consequences that the implementation relies on:
//
//   - CheckRead is called exactly once per read operation, not once per byte
//     or per file, so a walk (Grep) calls it once up front for the walk and
//     once per file whose bytes it opens.
//   - A read that is served entirely from an already-gated buffer (the second
//     half of a SedR window) does not re-call; the window is one read.
//
// CheckWrite MUST be idempotent and side-effect free: an operator may call it
// once per path it will touch, and a dry-run mode (feasibility check) calls it
// without any effect following. The Gate is expected to enforce the
// no-write-down *-property itself; the operator does not pre-check it.
//
// Both methods are called with the canonical path from Guard.Clean, so the Gate
// never has to re-parse or normalise.
type Gate interface {
	CheckRead(ctx context.Context, path string) error
	CheckWrite(ctx context.Context, path string) error
}

// gateCheck is the single call site for both actions. Keeping it in one place
// is what makes the "gate before bytes" property auditable and what lets the
// fake Gate in tests assert a strict call order: one function, one ordering.
func (o *Ops) gateCheck(ctx context.Context, act Action, path string) error {
	if err := ctx.Err(); err != nil {
		return newError(CodeCanceled, "operation cancelled")
	}
	switch act {
	case ActionRead:
		if err := o.gate.CheckRead(ctx, path); err != nil {
			return gateError("read", path, err)
		}
	case ActionWrite:
		if err := o.gate.CheckWrite(ctx, path); err != nil {
			return gateError("write", path, err)
		}
	default:
		// Unreachable: Action is a closed enum and every operator passes a
		// literal. Present so a future Action cannot silently skip the gate.
		return newError(CodeInternal, "fsops: unknown action")
	}
	return nil
}
