package main

import (
	"errors"
	"fmt"
	"io/fs"
	"sync/atomic"
	"testing"
	"time"
)

// flaky is a test-only capability: its first N executions fail transiently, then
// it reports ok. It lives here rather than in the ported set so the production
// table stays the sixteen real atoms.
type flakyCapability struct {
	fails atomic.Int32
}

func (f *flakyCapability) arm(times int32) { f.fails.Store(times) }

func (f *flakyCapability) exec(Job) (CapResult, error) {
	if f.fails.Add(-1) >= 0 {
		return CapResult{}, errors.New("resource busy")
	}
	return CapResult{Out: []byte("ok")}, nil
}

var flaky = &flakyCapability{}

func init() {
	registerCapability("test.flaky", &Capability{
		Prefix:     "test",
		Tool:       "Flaky",
		Permission: PermRead,
		Name:       "test",
		Observes:   true,
		Summary:    "test-only: fails transiently, then reports ok",
		Translate:  func([]string, map[string]string) (Request, error) { return Request{}, nil },
		Exec:       flaky.exec,
	})
}

// flakyServer wires the flaky capability into a registry, grants it, and turns
// the backoff into a recorded no-op so a retry test does not wait.
func flakyServer(t *testing.T) *Server {
	t.Helper()
	server := newBareServer(t, t.TempDir())
	if err := server.Registry.Commit(Manifest{
		ID: "test.flaky@1", Store: "user",
		Body: Body{Kind: "atomic", Impl: "test.flaky"},
	}, ""); err != nil {
		t.Fatal(err)
	}
	if err := server.Journal.Append(Grant{
		V: FormatVersion, Kind: KindGrant,
		GrantID: "g-flaky", User: "local",
		Capability: "test", Version: "test.flaky@1",
		IssuedBy: "human:test", MaxUses: 1,
	}); err != nil {
		t.Fatal(err)
	}
	server.Retry = DefaultRetry()
	server.Retry.Sleep = func(time.Duration) {}
	return server
}

func invokeFlaky(server *Server) (Outcome, error) {
	return server.invoke(Invocation{
		User: "local", Capability: "test", Manifest: "test.flaky@1",
	}, "flaky", nil, nil)
}

// TestBackoffDoublesUpToTheCap fixes the shape of the wait, with jitter removed
// so the sequence is assertable.
func TestBackoffDoublesUpToTheCap(t *testing.T) {
	policy := DefaultRetry()
	policy.Jitter = func(window time.Duration) time.Duration { return window }

	want := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
		800 * time.Millisecond,
		1600 * time.Millisecond,
		2 * time.Second,
		2 * time.Second,
	}
	for i, w := range want {
		if got := policy.Backoff(i + 1); got != w {
			t.Fatalf("attempt %d: wait %v, want %v", i+1, got, w)
		}
	}
}

// TestJitterStaysInsideTheUpperHalfOfItsWindow pins that the wait is randomized
// but never collapses to zero and never exceeds the window.
func TestJitterStaysInsideTheUpperHalfOfItsWindow(t *testing.T) {
	policy := DefaultRetry()
	for attempt := 1; attempt <= 6; attempt++ {
		window := policy.Window(attempt)
		for i := 0; i < 200; i++ {
			wait := policy.Backoff(attempt)
			if wait < window/2 || wait > window {
				t.Fatalf("attempt %d: wait %v outside [%v, %v]", attempt, wait, window/2, window)
			}
		}
	}
}

func TestRetryStopsAtTheAttemptLimit(t *testing.T) {
	policy := DefaultRetry()
	if _, ok := policy.Next(policy.MaxAttempts, 0); ok {
		t.Fatal("the last allowed attempt must not schedule another")
	}
	if _, ok := policy.Next(policy.MaxAttempts-1, 0); !ok {
		t.Fatal("an attempt below the limit must schedule another")
	}
	policy.MaxAttempts = 1
	if _, ok := policy.Next(1, 0); ok {
		t.Fatal("MaxAttempts 1 must disable retrying")
	}
}

func TestRetryStopsWhenTheBudgetWouldRunOut(t *testing.T) {
	policy := DefaultRetry()
	policy.Budget = 150 * time.Millisecond
	policy.Jitter = func(window time.Duration) time.Duration { return window }

	if _, ok := policy.Next(1, 100*time.Millisecond); ok {
		t.Fatal("a wait that would pass the budget must stop the retrying")
	}
	if _, ok := policy.Next(1, 10*time.Millisecond); !ok {
		t.Fatal("a wait that fits the budget must be scheduled")
	}
}

// TestRetryableErrorSeparatesRefusalFromFault is the classifier that keeps the
// loop from repeating a decision it cannot change.
func TestRetryableErrorSeparatesRefusalFromFault(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"refusal", CapError{Code: CodeTombstoned, Message: "gone"}, false},
		{"no impl", ErrNoImpl, false},
		{"denied", ErrDenied, false},
		{"missing file", fs.ErrNotExist, false},
		{"locked file", fs.ErrPermission, false},
		{"fault", errors.New("resource busy"), true},
		{"outcome says no", outcomeError{detail: "x", retry: false}, false},
		{"outcome says yes", outcomeError{detail: "x", retry: true}, true},
	}
	for _, tc := range cases {
		if got := retryableError(tc.err); got != tc.want {
			t.Fatalf("%s: retryable=%v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestReasonCodeClassifiesEveryFailure pins the closed table: an error becomes a
// class, and the class is what the log keeps.
func TestReasonCodeClassifiesEveryFailure(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"refusal", CapError{Code: CodeTombstoned, Message: "gone"}, CodeTombstoned},
		{"denial", deny(DenialNoGrant, "no grant"), string(DenialNoGrant)},
		{"no impl", ErrNoImpl, CodeNoImplementation},
		{"inverse", ErrInverse, CodeNotExpressible},
		{"denied", ErrDenied, CodeDenied},
		{"missing", fs.ErrNotExist, CodeNotFound},
		{"locked", fs.ErrPermission, CodePermission},
		{"exists", fs.ErrExist, CodeExists},
		{"wrapped", fmt.Errorf("write: %w", fs.ErrNotExist), CodeNotFound},
		{"unclassified", errors.New("resource busy"), CodeFault},
		{"coded wrapper", outcomeError{detail: "x", retry: true}, CodeDenied},
	}
	for _, tc := range cases {
		if got := reasonCode(tc.err); got != tc.want {
			t.Fatalf("%s: class %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestRetryIsATableOfClasses: the policy is the table, not a chain of guesses.
func TestRetryIsATableOfClasses(t *testing.T) {
	for code := range permanentCodes {
		if retryableCode(code) {
			t.Fatalf("class %q is in the permanent table but would be retried", code)
		}
	}
	if !retryableCode(CodeFault) {
		t.Fatal("an unclassified fault must be retried")
	}
	if !retryableCode("something.new") {
		t.Fatal("a class not in the table is a fault, so it is retried")
	}
	if retryableCode("") {
		t.Fatal("no error is not a retryable failure")
	}
}

// TestTransientFailureIsRetriedAndFolded is the contract: a fault is retried,
// every attempt is in the log under one call id, and folding reads the outcome
// that actually happened.
func TestTransientFailureIsRetriedAndFolded(t *testing.T) {
	server := flakyServer(t)
	flaky.arm(2)

	out, err := invokeFlaky(server)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("the third attempt must succeed, got %+v", out)
	}
	if out.Attempts != 3 {
		t.Fatalf("two faults then success is three attempts, got %d", out.Attempts)
	}

	calls := server.Journal.Calls()
	if len(calls) != 6 {
		t.Fatalf("two faults then a success is six records (permit, fail, permit, fail, permit, ok): got %d", len(calls))
	}
	for i, call := range calls {
		if call.CallID != out.CallID {
			t.Fatalf("record %d carries call id %q, want %q", i, call.CallID, out.CallID)
		}
	}
	wantEffects := []string{
		EffectPermit, EffectFail,
		EffectPermit, EffectFail,
		EffectPermit, EffectOK,
	}
	for i, want := range wantEffects {
		if calls[i].Effect != want {
			t.Fatalf("record %d effect %q, want %q", i, calls[i].Effect, want)
		}
	}
	if calls[4].Attempt != 3 || calls[5].Attempt != 3 {
		t.Fatalf("the last attempt must be numbered 3, got %d and %d", calls[4].Attempt, calls[5].Attempt)
	}
	if !calls[5].Terminal() {
		t.Fatal("the successful conclusion must close the call")
	}

	effective := server.Journal.EffectiveCalls()
	if len(effective) != 1 {
		t.Fatalf("five records describe one call, got %d effective", len(effective))
	}
	if effective[0].Effect != EffectOK {
		t.Fatalf("the effective outcome must be the conclusion that succeeded, got %q", effective[0].Effect)
	}
}

// TestExhaustedRetriesLeaveTheFailure is the other half: when the policy stops,
// the last outcome is the failure and the world never moved.
func TestExhaustedRetriesLeaveTheFailure(t *testing.T) {
	server := flakyServer(t)
	server.Retry.MaxAttempts = 3
	flaky.arm(10)

	out, err := invokeFlaky(server)
	if err != nil {
		t.Fatal(err)
	}
	if out.Permitted() || !out.Failed() {
		t.Fatalf("an exhausted call is a failure, got %+v", out)
	}
	if out.Attempts != 3 {
		t.Fatalf("want 3 attempts, got %d", out.Attempts)
	}
	if !out.MayRetry {
		t.Fatal("the last outcome must still say the fault was retryable")
	}
	if got := len(server.Journal.Snapshots()); got != 1 {
		t.Fatalf("no attempt may commit a frame, got %d frames", got)
	}
}

// TestRefusalIsRecordedOnceAndNotRetried: a CapError is a decision, so it stops
// the loop after one attempt but is still visible in the log as a failure.
func TestRefusalIsRecordedOnceAndNotRetried(t *testing.T) {
	server, path := tombstonedServer(t)
	before := len(server.Journal.Calls())

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{path},
	}, "", []string{path, "replacement\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Permitted() || !out.Failed() {
		t.Fatalf("a tombstone refusal is a failed call, got %+v", out)
	}
	if out.Attempts != 1 {
		t.Fatalf("a refusal must not be retried, got %d attempts", out.Attempts)
	}
	if out.MayRetry {
		t.Fatal("a refusal must not be marked retryable")
	}

	tail := server.Journal.Calls()[before:]
	if len(tail) != 3 {
		t.Fatalf("want a permit, a failure and a close, got %d records", len(tail))
	}
	wantEffects := []string{EffectPermit, EffectFail, EffectClosed}
	for i, want := range wantEffects {
		if tail[i].Effect != want {
			t.Fatalf("record %d effect %q, want %q", i, tail[i].Effect, want)
		}
	}
	effective := server.Journal.EffectiveCalls()
	if last := effective[len(effective)-1]; last.Effect != EffectClosed {
		t.Fatalf("folding must read the refusal, got %q", last.Effect)
	}
}

// TestFailureDoesNotSpendTheGrant pins the folding rule where it is observable:
// a call that did not happen leaves the grant unspent, so the only use is still
// available for the call that will happen.
func TestFailureDoesNotSpendTheGrant(t *testing.T) {
	server := flakyServer(t)
	server.Retry.MaxAttempts = 1
	flaky.arm(1)

	out, err := invokeFlaky(server)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Failed() {
		t.Fatalf("the first call must fail, got %+v", out)
	}
	if used := server.usedUses("g-flaky"); used != 0 {
		t.Fatalf("a failed call must not spend the grant, used=%d", used)
	}

	out, err = invokeFlaky(server)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("the second call must be allowed and succeed, got %+v", out)
	}
	if used := server.usedUses("g-flaky"); used != 1 {
		t.Fatalf("one call happened, used=%d", used)
	}
}

// TestNoOpChangeLeavesNoTimelineStep is the folding the user asked for: an
// instruction that replaces a file with itself is permitted, but the world does
// not move, so time travel gains no step and no backward to undo.
func TestNoOpChangeLeavesNoTimelineStep(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	frames := len(server.Journal.Snapshots())

	first, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1", Paths: []string{"same.txt"},
	}, "", []string{"same.txt", "identical\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Mutated || len(server.Journal.Snapshots()) != frames+1 {
		t.Fatalf("the first write must move the world, got %+v", first)
	}

	second, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1", Paths: []string{"same.txt"},
	}, "", []string{"same.txt", "identical\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Permitted() {
		t.Fatalf("the instruction is valid; it simply changes nothing, got %+v", second)
	}
	if second.Mutated {
		t.Fatal("writing identical bytes must not report a mutation")
	}
	if got := len(server.Journal.Snapshots()); got != frames+1 {
		t.Fatalf("a no-op must not add a timeline step: %d frames, want %d", got, frames+1)
	}
	if second.Backward != "" {
		t.Fatalf("a no-op must have nothing to undo, got %q", second.Backward)
	}
}
