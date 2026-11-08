package main

import (
	"errors"
	"fmt"
	"time"
)

// The executor is the single door every capability invocation goes through.
// It does four things in this order, and nothing else may do them:
//
//	resolve  -> which manifest implements this capability
//	authorize-> permit or deny, with the matching rule id
//	commit   -> append the call record (a deny stops here)
//	execute  -> run the capability, then append the frame if the world moved
//
// Recording lives here rather than at each call site on purpose: a record that
// a hand-written handler appends describes something that never went through
// the executor, which makes the record a claim rather than evidence.

// maxResultBytes is what one observation may put in front of a caller. Four
// kilobytes is the agent's budget, not the store's: a model reads the answer, and
// a 100 KiB file arriving whole would spend the context that the next step needs.
// A result over the cap says so and says how to ask for less.
const maxResultBytes = 4 << 10

// capResult truncates an observation at maxResultBytes and marks the cut, so a
// caller can tell a short answer from a clipped one.
func capResult(out []byte) []byte {
	if len(out) <= maxResultBytes {
		return out
	}
	trimmed := append([]byte{}, out[:maxResultBytes]...)
	return append(trimmed, fmt.Sprintf("\n…[truncated: %d bytes total; read in parts]\n", len(out))...)
}

// Invocation is one requested capability use.
type Invocation struct {
	User       string
	Capability string
	Manifest   string
	Run        string
	Step       int
	Paths      []string
	// CallID ties the attempts of one logical call together. Empty means the
	// executor allocates one; the retry loop passes the first one back.
	CallID string
	// Attempt is 1 for the first try, higher for a retry.
	Attempt int
	// Base is the world this instruction was computed against, when the caller
	// wants to say so. It is a precondition on the message, not a freshness
	// promise: a reader may render a stale world, but a writer may not commit
	// against one.
	Base string
	// Trace and Parent join this call to a causal tree. A root call leaves both
	// empty, and the executor makes the call its own trace.
	Trace  string
	Parent string
	// Origin names the kind of world change this call makes (edit, undo,
	// import). It is not the call linkage — the frame's call_id is — so the
	// two stay separate: origin says what, call_id says who.
	Origin string
}

// Outcome is what the caller feeds back to a UI or a planner. A deny is a
// normal outcome, not an error: it is information the next step depends on. A
// fail is a permitted call that did not happen, so the world is where it was.
type Outcome struct {
	CallID string
	Effect string
	RuleID string
	// Code is the failure class of a failed call, or the denial class of a
	// refused one: the machine-readable half of Detail.
	Code     string
	Detail   string
	Frame    string
	Out      []byte
	Backward string
	Mutated  bool
	Attempts int
	// MayRetry is the executor's opinion, not the caller's instruction: the
	// attempt failed in a way that repeating it could fix.
	MayRetry bool
}

// Permitted reports whether the capability ran.
func (o Outcome) Permitted() bool { return o.Effect == EffectOK || o.Effect == EffectPermit }

// Failed reports whether the call was permitted and did not happen — either the
// last attempt failed, or the retry loop closed on it.
func (o Outcome) Failed() bool { return o.Effect == EffectFail || o.Effect == EffectClosed }

// ErrDenied is what callers see when an invocation was refused.
var ErrDenied = errors.New("denied")

// invoke authorizes, records and runs one invocation, then retries a failed
// execution under the server's policy.
//
// Each attempt is its own trip through the actor, so a backoff never holds the
// writer: the world is free to move between attempts, which is correct because
// the next attempt is authorized again.
func (s *Server) invoke(inv Invocation, instruction string, args []string, meta map[string]string) (Outcome, error) {
	policy := s.Retry.orDefault()
	started := policy.Clock()

	var out Outcome
	for attempt := 1; ; attempt++ {
		inv.Attempt = attempt
		err := s.mutate(func() error {
			out = s.invokeOnActor(inv, instruction, args, meta)
			return nil
		})
		if err != nil {
			return out, err
		}
		if inv.CallID == "" {
			inv.CallID = out.CallID
		}
		if !out.MayRetry {
			if out.Failed() {
				s.closeCall(inv, out, attempt, policy.Clock().Sub(started))
				out.Effect = EffectClosed
			}
			return out, nil
		}
		wait, ok := policy.Next(attempt, policy.Clock().Sub(started))
		if !ok {
			s.closeCall(inv, out, attempt, policy.Clock().Sub(started))
			out.Effect = EffectClosed
			return out, nil
		}
		policy.Sleep(wait)
	}
}

// closeCall records that the retry loop stopped. Without it the last record of a
// failed call would be a failure with no conclusion, which reads the same as a
// process that died mid-call; the two are different facts and both are worth
// telling apart.
func (s *Server) closeCall(inv Invocation, out Outcome, attempt int, spent time.Duration) {
	// The call is already reported to the caller; a log that cannot take this
	// last line must not change the outcome into something it is not.
	_ = s.mutate(func() error { return s.closeCallOnActor(inv, out, attempt, spent) })
}

// traceOf is the trace a call belongs to: the one it declared, or its own id
// when it is a root.
func traceOf(inv Invocation, callID string) string {
	if inv.Trace != "" {
		return inv.Trace
	}
	return callID
}

// closeCallOnActor is the same record for callers already on the writer, where
// there is no retry loop and nothing else will conclude the call.
func (s *Server) closeCallOnActor(inv Invocation, out Outcome, attempt int, spent time.Duration) error {
	return s.Journal.Append(CallRecord{
		V: FormatVersion, Kind: KindCall,
		CallID: out.CallID, Run: inv.Run, Step: inv.Step, Attempt: attempt,
		TraceID: traceOf(inv, out.CallID), ParentID: inv.Parent,
		User: inv.User, Capability: inv.Capability, Manifest: inv.Manifest,
		Paths: inv.Paths, Effect: EffectClosed, RuleID: out.RuleID, Code: out.Code,
		Detail: fmt.Sprintf("stopped after %d attempt(s) in %s", attempt, spent.Round(time.Millisecond)),
		At:     s.Now(),
	})
}

// invokeOnActor is the executor body. Callers already running on the single
// writer use this directly; the actor is not re-entrant, so they get one attempt
// and no backoff — a wait here would stop every other write.
func (s *Server) invokeOnActor(inv Invocation, instruction string, args []string, meta map[string]string) Outcome {
	attempt := inv.Attempt
	if attempt < 1 {
		attempt = 1
	}
	cap, capErr := s.resolve(inv.Manifest)
	var request Request
	if capErr == nil {
		request, capErr = cap.Translate(args, meta)
	}
	// The paths a call will touch are the capability's answer, not the caller's:
	// a grant is checked against what is about to happen, and a move touches two
	// names even though the instruction names one.
	if capErr == nil {
		inv.Paths = cap.targets(request)
	}

	rule, grant, cause := s.authorize(inv, cap, capErr)

	callID := inv.CallID
	if callID == "" {
		callID = s.callID(inv)
	}
	// The instruction is recorded before anything is resolved, so "it was
	// accepted" and "what it was" survive even when the manifest turns out not
	// to exist. A retry does not repeat this record: there was one arrival.
	if attempt == 1 {
		command := CommandRecord{
			V: FormatVersion, Kind: KindCommand,
			CallID: callID, Run: inv.Run, Step: inv.Step,
			TraceID: traceOf(inv, callID), ParentID: inv.Parent,
			User: inv.User, Capability: inv.Capability, Manifest: inv.Manifest,
			Origin: inv.Origin, Instruction: instruction,
			Args: args, Meta: meta, Paths: inv.Paths, Base: inv.Base, At: s.Now(),
		}
		if err := s.Journal.Append(command); err != nil {
			// Nothing was accepted, so nothing is pending: no permit, no frame,
			// and no retry — the log may hold half a line and appending again
			// would write after it.
			return Outcome{CallID: callID, Effect: EffectClosed, Detail: err.Error(), Attempts: attempt}
		}
	}
	call := CallRecord{
		V:          FormatVersion,
		Kind:       KindCall,
		CallID:     callID,
		Run:        inv.Run,
		Step:       inv.Step,
		Attempt:    attempt,
		TraceID:    traceOf(inv, callID),
		ParentID:   inv.Parent,
		User:       inv.User,
		Capability: inv.Capability,
		Manifest:   inv.Manifest,
		Paths:      inv.Paths,
		At:         s.Now(),
	}
	if cap != nil {
		call.AuthRef = cap.AuthRef
	}

	// fail records a permitted call that did not happen. The permit is already
	// history, so the failure is appended beside it rather than replacing it.
	// failWith states the class explicitly, for the cases where it is a property
	// of the capability rather than of the error.
	failWith := func(err error, code string, retry bool) Outcome {
		rec := call
		rec.Effect = EffectFail
		rec.Code = code
		rec.Detail = err.Error()
		if aerr := s.Journal.Append(rec); aerr != nil {
			return Outcome{CallID: callID, Effect: EffectFail, RuleID: rule, Code: code, Detail: aerr.Error(), Attempts: attempt}
		}
		return Outcome{
			CallID: callID, Effect: EffectFail, RuleID: rule, Code: code, Detail: err.Error(),
			Attempts: attempt, MayRetry: retry,
		}
	}
	fail := func(err error, retry bool) Outcome { return failWith(err, reasonCode(err), retry) }

	if rule != RuleGrantMatch {
		call.Effect = EffectDeny
		call.RuleID = rule
		call.Code = reasonCode(cause)
		call.Detail = denyDetail(rule, cause)
		if err := s.Journal.Append(call); err != nil {
			return Outcome{CallID: call.CallID, Effect: EffectDeny, RuleID: rule, Detail: err.Error(), Attempts: attempt}
		}
		return Outcome{
			CallID: call.CallID, Effect: EffectDeny, RuleID: rule,
			Code: call.Code, Detail: call.Detail, Attempts: attempt,
		}
	}

	call.Effect = EffectPermit
	call.RuleID = rule
	call.GrantID = grant.GrantID
	if err := s.Journal.Append(call); err != nil {
		return Outcome{CallID: call.CallID, Effect: EffectDeny, RuleID: rule, Detail: err.Error(), Attempts: attempt}
	}

	// A caller that named the world it computed its instruction against gets that
	// precondition honoured here, and its refusal recorded here. A stale reader is
	// harmless; a stale writer would overwrite a change it never saw.
	if inv.Base != "" {
		latest, ok := s.Journal.LatestSnapshot()
		if !ok || latest.ID != inv.Base {
			have := ""
			if ok {
				have = ShortID(latest.ID)
			}
			return fail(CapError{
				Code: CodeSuperseded,
				Message: fmt.Sprintf("computed against %s, the world is at %s",
					ShortID(inv.Base), have),
			}, false)
		}
	}

	job := Job{
		Request: request,
		World:   s.Journal.Projected(),
		Deleted: s.Journal.Tombstones(),
		Store:   s.Store,
		Module:  s.module(),
	}
	result, err := cap.Exec(job)
	if err != nil {
		// The permit is already history; the failure is the outcome.
		return fail(err, retryableError(err))
	}

	out := Outcome{CallID: call.CallID, Effect: EffectOK, RuleID: rule, Out: capResult(result.Out), Attempts: attempt}
	if len(result.Changes) == 0 {
		if err := s.settle(call); err != nil {
			out.Detail = "the call ran but its completion was not recorded: " + err.Error()
		}
		return out
	}

	// A world change names the call that caused it, and carries the inverse as a
	// command so it can be replayed through this same door. The text was built by
	// the capability that made the change; the executor only records it.
	backward := result.Backward
	if cap.Mutates && backward == "" {
		return fail(fmt.Errorf("%w: %s moved the world without an inverse",
			ErrNoImpl, inv.Manifest), false)
	}
	frame := s.frameFor(result.Changes, call.CallID, instruction, inv.Origin, backward)
	// An external capability already moved the bytes; the runtime records what it
	// sees instead of writing it again.
	commit := s.World.commitFrame
	if cap.External {
		commit = s.World.commitObserved
	}
	if err := commit(s.Journal, frame); err != nil {
		var conflict ConflictError
		if errors.As(err, &conflict) {
			code, retry := conflictCode(cap)
			return failWith(err, code, retry)
		}
		// The log is the thing that just failed, so it is not written to again;
		// a half-written line must not be followed by a record that claims to
		// describe it. The failure is reported to the caller only.
		return Outcome{
			CallID: call.CallID, Effect: EffectFail, RuleID: rule,
			Detail: err.Error(), Attempts: attempt,
		}
	}
	out.Frame = frame.ID
	out.Backward = backward
	out.Mutated = true
	if err := s.settle(call); err != nil {
		out.Detail = "the call ran but its completion was not recorded: " + err.Error()
	}
	return out
}

// settle records that a call finished. It is written after the frame, so a crash
// in between leaves the change visible and the conclusion missing — a state that
// says "this happened, and we do not know how it ended", which is the truth.
func (s *Server) settle(call CallRecord) error {
	done := call
	done.Effect = EffectOK
	return s.Journal.Append(done)
}

// conflictCode says who re-drives a commit conflict.
//
// A change that stays inside this process is re-based and re-run by the
// orchestrator: its inverse exists, so the world can be reasoned about and the
// same instruction can be applied again against the state that is actually
// there. An external effect is not driven twice — doing so would apply it twice
// — so the broker records the conflict and stops.
func conflictCode(cap *Capability) (string, bool) {
	if cap != nil && !cap.External {
		return CodeConflict, true
	}
	return CodeConflictIrreversible, false
}

// denyDetail is the prose half of a denial; the class is in the record beside it.
func denyDetail(rule string, cause error) string {
	if cause != nil {
		return cause.Error()
	}
	return rule
}

func (s *Server) callID(inv Invocation) string {
	if inv.Run != "" && inv.Step > 0 {
		return fmt.Sprintf("%s-s%d", inv.Run, inv.Step)
	}
	l, c := s.clock().Next(time.Now().UnixNano())
	return FormatHLC(l, c)
}

// clock is the server's hybrid clock. A server opened from disk has it seeded
// from the log; a bare Server literal built by a test gets a fresh one.
func (s *Server) clock() *HLC {
	if s.Clock == nil {
		s.Clock = &HLC{}
	}
	return s.Clock
}

// authorize walks the rule rows in order and stops at the first hit.
func (s *Server) authorize(inv Invocation, cap *Capability, resolveErr error) (string, Grant, error) {
	if resolveErr != nil {
		return RuleNoManifest, Grant{}, resolveErr
	}
	checkpoint, ok := s.Journal.LatestSnapshot()
	if !ok {
		return RuleNoManifest, Grant{}, fmt.Errorf("no committed world yet")
	}
	tool := capTool{name: inv.Manifest, capability: cap.Name, cap: cap}
	now := s.Now()

	var last error
	spent := s.spentUses()
	for _, grant := range s.Journal.Grants() {
		if err := grant.AuthorizeFor(inv.User, tool, inv.Paths, s.checkpointAt(checkpoint), now, spent[grant.GrantID]); err != nil {
			last = err
			continue
		}
		return RuleGrantMatch, grant, nil
	}
	if last == nil {
		return RuleDefaultDeny, Grant{}, deny(DenialNoGrant, "no grant for %s", inv.Manifest)
	}
	return RuleDefaultDeny, Grant{}, last
}

// spentUses counts, per grant, how many calls are charged to it. The count is
// never stored: a stored counter could disagree with the calls that produced it,
// and then there would be no way to tell which one was right.
//
// A call is charged when it concluded successfully, or when a frame names it —
// which covers a call that committed its change and then died before writing its
// conclusion, and every call in a journal written before conclusions existed. A
// call that failed, or that was interrupted before committing, is charged
// nothing: the world did not move, so there is nothing to charge for.
func (s *Server) spentUses() map[string]int {
	committed := s.Journal.CommittedCalls()
	out := map[string]int{}
	for _, call := range s.Journal.EffectiveCalls() {
		if call.GrantID == "" {
			continue
		}
		if call.Effect == EffectOK || (call.Effect == EffectPermit && committed[call.CallID]) {
			out[call.GrantID]++
		}
	}
	return out
}

// usedUses is the spent count for one grant.
func (s *Server) usedUses(grantID string) int {
	if grantID == "" {
		return 0
	}
	return s.spentUses()[grantID]
}

// resolve maps a manifest id to a runnable capability, through the registry.
// The registry is the only table of capabilities: a manifest's Body.Impl is the
// only thing that names code.
func (s *Server) resolve(manifest string) (*Capability, error) {
	m, err := s.Registry.Lookup(manifest)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoManifest, err)
	}
	if m.Tombstone {
		return nil, fmt.Errorf("%w: manifest %q is tombstoned", ErrNoManifest, manifest)
	}
	if m.Body.Kind != "atomic" {
		return nil, fmt.Errorf("%w: %q is %s, not atomic; composition arrives later",
			ErrNoImpl, manifest, m.Body.Kind)
	}
	return CapabilityFor(m.Body.Impl)
}

// frameFor builds the delta frame for one committed change set. The instruction
// is the caller's description of the gesture; the frame carries the call id and
// the inverse command, so a world change names what happened, who caused it,
// and how to undo it.
func (s *Server) frameFor(changes []Change, callID, instruction, origin, backward string) SnapshotRecord {
	parent := ""
	if latest, ok := s.Journal.LatestSnapshot(); ok {
		parent = latest.ID
	}
	if instruction == "" {
		instruction = "call " + callID
	}
	if origin == "" {
		origin = "call"
	}
	inverse := make([]Change, 0, len(changes))
	for _, change := range changes {
		inverse = append(inverse, change.Invert())
	}
	return SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID:          DeltaID(parent, changes, inverse, instruction),
		Parent:      parent,
		At:          s.Now(),
		Origin:      origin,
		Instruction: instruction,
		Forward:     changes,
		Backward:    inverse,
		CallID:      callID,
		BackwardCmd: backward,
	}
}
