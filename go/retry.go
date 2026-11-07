package main

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"time"
)

// A failed execution is retried automatically, with a randomized exponential
// backoff, until it succeeds, is refused, or the budget runs out.
//
// Two properties make retrying this executor safe rather than optimistic:
//
//   - A capability computes its change and returns it; the executor commits the
//     frame afterwards. A failed execution therefore leaves no frame, so running
//     it again cannot apply the same change twice. Blobs written on the way are
//     content-addressed, so writing them again is a no-op.
//   - An attempt is a fresh invocation, not a resumed one. It goes back through
//     authorization and is recorded again under the same call id with a higher
//     attempt number. A grant spent in between is honoured, not bypassed.
//
// A refusal is not a fault. Retrying a decision only repeats the decision, so
// the classifier below separates the two and never retries the former.

// RetryPolicy bounds automatic retries.
type RetryPolicy struct {
	// MaxAttempts counts the first try. 1 turns retrying off.
	MaxAttempts int
	// Base is the backoff window after the first failure; it doubles per attempt
	// up to Cap.
	Base time.Duration
	Cap  time.Duration
	// Budget is the wall clock one invocation may spend in total, waits included.
	Budget time.Duration

	// Sleep, Clock and Jitter are seams: production uses the real ones, tests
	// substitute them so a backoff test does not take eight seconds.
	Sleep  func(time.Duration)
	Clock  func() time.Time
	Jitter func(window time.Duration) time.Duration
}

// DefaultRetry is sized for a local filesystem: long enough to ride out a
// transient sharing violation, short enough that a hopeless call fails in about
// a second instead of hanging a request.
func DefaultRetry() RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 5,
		Base:        100 * time.Millisecond,
		Cap:         2 * time.Second,
		Budget:      8 * time.Second,
		Sleep:       time.Sleep,
		Clock:       time.Now,
		Jitter:      equalJitter,
	}
}

// orDefault fills the zero fields, so a Server literal built by a test gets a
// working policy instead of an infinite loop of zero-length waits.
func (p RetryPolicy) orDefault() RetryPolicy {
	d := DefaultRetry()
	if p.MaxAttempts == 0 {
		p.MaxAttempts = d.MaxAttempts
	}
	if p.Base == 0 {
		p.Base = d.Base
	}
	if p.Cap == 0 {
		p.Cap = d.Cap
	}
	if p.Budget == 0 {
		p.Budget = d.Budget
	}
	if p.Sleep == nil {
		p.Sleep = d.Sleep
	}
	if p.Clock == nil {
		p.Clock = d.Clock
	}
	if p.Jitter == nil {
		p.Jitter = d.Jitter
	}
	return p
}

// equalJitter spreads a wait over the upper half of its window. Full jitter (the
// whole window) admits near-zero waits, which turns a burst of retries into a
// burst of attempts; the lower bound is what makes a backoff a backoff.
func equalJitter(window time.Duration) time.Duration {
	if window <= 0 {
		return 0
	}
	half := window / 2
	return half + time.Duration(rand.Int64N(int64(half)+1))
}

// Window is the backoff window after the given attempt (1-based) failed, before
// jitter is applied.
func (p RetryPolicy) Window(attempt int) time.Duration {
	window := p.Base
	for i := 1; i < attempt; i++ {
		if window >= p.Cap {
			break
		}
		window *= 2
	}
	if p.Cap > 0 && window > p.Cap {
		window = p.Cap
	}
	return window
}

// Backoff is the actual wait after the given attempt failed.
func (p RetryPolicy) Backoff(attempt int) time.Duration {
	return p.Jitter(p.Window(attempt))
}

// Next is the wait before the following attempt. ok is false when the policy
// stops: attempts are used up, or the wait would take the invocation past its
// budget. spent is how long the invocation has already been running.
func (p RetryPolicy) Next(attempt int, spent time.Duration) (time.Duration, bool) {
	if attempt >= p.MaxAttempts {
		return 0, false
	}
	wait := p.Backoff(attempt)
	if p.Budget > 0 && spent+wait > p.Budget {
		return 0, false
	}
	return wait, true
}

// A failure is a type before it is a sentence. Every failed call records its
// class — a token from the closed table below — beside the human detail, so the
// retry decision and any later report read the log instead of parsing prose.
// The class also bounds what can go wrong: there is no open-ended set of
// reasons, which is what makes "which failures are retried" answerable by
// reading one table.

const (
	// CodeNoImplementation: the manifest names code this build does not carry.
	CodeNoImplementation = "no_implementation"
	// CodeNoManifest: no manifest was ever registered under that name.
	CodeNoManifest = "no_manifest"
	// CodeNotExpressible: the inverse exists in principle but not as a command.
	CodeNotExpressible = "inverse_not_expressible"
	// CodeBadInstruction: the text is not a command in this grammar. Nothing was
	// authorized, so there is nothing to retry.
	CodeBadInstruction = "bad_instruction"
	// CodeInterrupted: an attempt was left open and settled by the broker instead
	// of concluding. Redriving it would apply an effect nobody watched finish.
	CodeInterrupted = "interrupted"
	// CodeNotFound, CodePermission, CodeExists are filesystem verdicts.
	CodeNotFound   = "not_found"
	CodePermission = "permission"
	CodeExists     = "exists"
	// CodeDenied, CodeClosed and CodeSuperseded come from the writer itself.
	CodeDenied     = "denied"
	CodeClosed     = "closed"
	CodeSuperseded = "superseded"
	// CodeConflict means the change was computed against a world that moved.
	// Whether it is retried is decided by the capability, not by the code: a
	// reversible change is re-based and re-run by the orchestrator.
	CodeConflict = "conflict"
	// CodeConflictIrreversible is the same conflict for an effect that cannot be
	// taken back. The broker records it and stops, because driving an
	// irreversible effect twice would apply it twice.
	CodeConflictIrreversible = "conflict_irreversible"
	// CodeFault is the class of anything unclassified: the only class that is
	// retried by default, because nothing about it says the outcome is decided.
	CodeFault = "fault"
)

// Coded is an error that names its class. The class is stable and finite; the
// sentence beside it is for people.
type Coded interface {
	error
	Kind() string
}

// permanentCodes are the classes that repeat themselves: a decision about this
// request, or a verdict the filesystem will give again. Everything else is a
// fault, and a fault is worth another attempt.
var permanentCodes = map[string]bool{
	CodeNoImplementation:     true,
	CodeNoManifest:           true,
	CodeNotExpressible:       true,
	CodeBadInstruction:       true,
	CodeInterrupted:          true,
	CodeConflictIrreversible: true,
	CodeNotFound:             true,
	CodePermission:           true,
	CodeExists:               true,
	CodeDenied:               true,
	CodeClosed:               true,
	CodeSuperseded:           true,
	CodeTombstoned:           true,
	// Denials: the authorization decision is made, not deferred.
	string(DenialNoGrant):   true,
	string(DenialNotYet):    true,
	string(DenialExpired):   true,
	string(DenialNotCausal): true,
	string(DenialApprover):  true,
	string(DenialExhausted): true,
}

// reasonCode classifies an error. It never returns "" : an unclassified failure
// is a fault, which is a class and not a hole.
func reasonCode(err error) string {
	if err == nil {
		return ""
	}
	var coded Coded
	if errors.As(err, &coded) {
		return coded.Kind()
	}
	switch {
	case errors.Is(err, ErrNoManifest):
		return CodeNoManifest
	case errors.Is(err, ErrNoImpl):
		return CodeNoImplementation
	case errors.Is(err, ErrInverse):
		return CodeNotExpressible
	case errors.Is(err, ErrBadInstruction):
		return CodeBadInstruction
	case errors.Is(err, ErrDenied):
		return CodeDenied
	case errors.Is(err, errClosed):
		return CodeClosed
	case errors.Is(err, errSuperseded):
		return CodeSuperseded
	case errors.Is(err, fs.ErrNotExist):
		return CodeNotFound
	case errors.Is(err, fs.ErrPermission):
		return CodePermission
	case errors.Is(err, fs.ErrExist):
		return CodeExists
	}
	return CodeFault
}

// retryableCode answers the only question the retry loop asks. It is a lookup,
// not a judgement: adding a class to the table is the whole policy change.
func retryableCode(code string) bool {
	if code == "" {
		return false
	}
	return !permanentCodes[code]
}

// retryableError reports whether running the same invocation again could
// succeed.
func retryableError(err error) bool {
	if err == nil {
		return false
	}
	// A caller that knows better says so, and is believed: the outcome already
	// carries the executor's opinion, and re-deriving it from text would lose it.
	var marked interface{ Retryable() bool }
	if errors.As(err, &marked) {
		return marked.Retryable()
	}
	return retryableCode(reasonCode(err))
}

// outcomeError carries a failed call out of the writer without losing whether
// repeating it could help. It still unwraps to ErrDenied, so a caller that only
// wants "it did not happen" keeps working.
type outcomeError struct {
	detail string
	retry  bool
}

func (e outcomeError) Error() string   { return e.detail }
func (e outcomeError) Unwrap() error   { return ErrDenied }
func (e outcomeError) Retryable() bool { return e.retry }
