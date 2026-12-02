package gateway

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"
)

// This file is the shared test harness: one fake backend, one deterministic clock,
// one server constructor. The Host allowlist names testPort (defined in
// origin_test.go) without a real socket.

// testAdminByte is the fill byte of the test admin token. Pinned so a test that
// leaks the token into an assertion is obvious.
const testAdminByte = 0x5a

// testNowMs is the fixed clock the fake engine and server share.
const testNowMs int64 = 1_700_000_000_000

// testPort is the authority the tests claim to be bound to. It is never dialled:
// handlers are driven directly through httptest.NewRecorder, so no socket is opened.
const testPort = 53121

// testServer builds a Server with a NullBackend, a deterministic token and clock.
func testServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(Options{
		Backend: NullBackend{},
		Admin:   MintForTest(testAdminByte),
		Port:    testPort,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:     fixedClock(),
		SSEHold: time.Hour, // never fires during a test
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

// fixedClock returns a clock pinned to testNowMs.
func fixedClock() func() time.Time {
	at := time.UnixMilli(testNowMs)
	return func() time.Time { return at }
}

// cryptoRandReader returns crypto/rand.Reader, or fails the test.
func cryptoRandReader(t *testing.T) io.Reader {
	t.Helper()
	if rand.Reader == nil {
		t.Fatal("crypto/rand.Reader is nil")
	}
	return rand.Reader
}

// shortReader yields n bytes of filler then EOF, so a truncated entropy read can
// be simulated deterministically.
type shortReader struct{ have int }

// Read implements io.Reader.
func (r *shortReader) Read(p []byte) (int, error) {
	if r.have <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if n > r.have {
		n = r.have
	}
	for i := 0; i < n; i++ {
		p[i] = 0x11
	}
	// Decrement so a second Read sees the shortfall: without this the reader would
	// refill the buffer and a "truncated" source would look complete.
	r.have -= n
	return n, nil
}

// fakeEngine is the in-memory ExecEngine used by the ticket tests. It applies the
// same predicates as the SQL so the test is a differential reference, not a mock of
// the answer.
type fakeEngine struct {
	tickets map[string]*fakeTicket
	nowMs   int64
	// execErr, when set, makes every update fail for the error-path test.
	execErr error
	// rowsOverride, when non-nil, replaces the computed rows-affected count.
	rowsOverride *int64
}

// fakeTicket is one exec_tickets row plus its joined turn/session state.
type fakeTicket struct {
	consumed    int
	expiresAtMs int64
	revoked     int
	turnExpMs   int64
	waitState   string
	missingTurn bool
}

// newFakeEngine returns an engine with the given tickets.
func newFakeEngine(tickets map[string]*fakeTicket) *fakeEngine {
	return &fakeEngine{tickets: tickets, nowMs: testNowMs}
}

// ExecUpdate applies consumeExecTicketSQL's semantics in Go. It deliberately reads
// the constants' meaning rather than parsing SQL, so a mutation to either the SQL
// text or this logic makes the test disagree and fail.
func (f *fakeEngine) ExecUpdate(ctx context.Context, query string, args ...any) (int64, error) {
	if f.execErr != nil {
		return 0, f.execErr
	}
	if len(args) != 3 {
		return 0, errArgs
	}
	ticketID, _ := args[0].(string)
	t, ok := f.tickets[ticketID]
	if !ok {
		return 0, nil
	}
	if f.rowsOverride != nil {
		return *f.rowsOverride, nil
	}
	expiry, _ := args[1].(int64)
	if t.consumed != 0 || t.expiresAtMs <= expiry || t.missingTurn {
		return 0, nil
	}
	if t.revoked != 0 || t.turnExpMs <= expiry || t.waitState != execReadyState {
		return 0, nil
	}
	t.consumed = 1
	return 1, nil
}

// QueryRow returns a scanner over the ticket's joined state.
func (f *fakeEngine) QueryRow(ctx context.Context, query string, args ...any) rowScanner {
	ticketID, _ := args[0].(string)
	t, ok := f.tickets[ticketID]
	if !ok {
		return fakeRow{err: errNoRows}
	}
	return fakeRow{values: []any{t.consumed, t.expiresAtMs, t.revoked, t.turnExpMs, t.waitState}}
}

// NowMs returns the engine's injected clock.
func (f *fakeEngine) NowMs() int64 { return f.nowMs }

// fakeRow is a rowScanner over a fixed value list.
type fakeRow struct {
	values []any
	err    error
}

// Scan implements rowScanner with the same nil-pointer handling as database/sql:
// a NULL column scanned into a non-nil pointer target sets it to nil.
func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errColumnCount
	}
	for i, d := range dest {
		if err := assign(d, r.values[i]); err != nil {
			return err
		}
	}
	return nil
}

// assign copies one value into a scan destination.
func assign(dest, value any) error {
	switch d := dest.(type) {
	case *int:
		v, ok := value.(int)
		if !ok {
			return errColumnCount
		}
		*d = v
	case *int64:
		v, ok := value.(int64)
		if !ok {
			return errColumnCount
		}
		*d = v
	case **int:
		v, ok := value.(int)
		if !ok {
			return errColumnCount
		}
		*d = &v
	case **int64:
		v, ok := value.(int64)
		if !ok {
			return errColumnCount
		}
		*d = &v
	case **string:
		v, ok := value.(string)
		if !ok {
			return errColumnCount
		}
		*d = &v
	default:
		return errColumnCount
	}
	return nil
}

// recordingBackend is a Backend that records the call it received and returns a
// fixed value, so dispatch tests can prove the exact backend method ran.
type recordingBackend struct {
	called   string
	lastCall json.RawMessage
	err      error
}

// ListRoots records the call.
func (b *recordingBackend) ListRoots(ctx context.Context, p ListRootsParams) (ListRootsResult, error) {
	b.record("workspace.list_roots", p)
	return ListRootsResult{Roots: []Root{{MountPath: "p/fs_1", HostPath: "/h", IsPrivate: 1, Live: true}}}, b.err
}

// Query records the call.
func (b *recordingBackend) Query(ctx context.Context, p QueryParams) (QueryResult, error) {
	b.record("eh.query", p)
	return QueryResult{Items: []TxLogRow{}, HasMore: false}, b.err
}

// Diff records the call.
func (b *recordingBackend) Diff(ctx context.Context, p DiffParams) (DiffResult, error) {
	b.record("eh.diff", p)
	return DiffResult{ChangedPaths: []ChangedPath{}}, b.err
}

// Reconstruct records the call.
func (b *recordingBackend) Reconstruct(ctx context.Context, p ReconstructParams) (ReconstructResult, error) {
	b.record("eh.reconstruct", p)
	return ReconstructResult{SnapID: p.SnapID}, b.err
}

// Fork records the call.
func (b *recordingBackend) Fork(ctx context.Context, p ForkParams) (ForkResult, error) {
	b.record("eh.fork", p)
	return ForkResult{BranchID: "b1"}, b.err
}

// RollbackTo records the call.
func (b *recordingBackend) RollbackTo(ctx context.Context, p RollbackParams) (RollbackResult, error) {
	b.record("eh.rollback_to", p)
	return RollbackResult{NewSnapID: "s1"}, b.err
}

// ListBranches records the call.
func (b *recordingBackend) ListBranches(ctx context.Context, p ListBranchesParams) (ListBranchesResult, error) {
	b.record("branch.list", p)
	return ListBranchesResult{Branches: []Branch{}}, b.err
}

// ListSessions records the call.
func (b *recordingBackend) ListSessions(ctx context.Context, p ListSessionsParams) (ListSessionsResult, error) {
	b.record("session.list", p)
	return ListSessionsResult{Items: []SessionRow{}}, b.err
}

// GetSession records the call.
func (b *recordingBackend) GetSession(ctx context.Context, p GetSessionParams) (SessionResult, error) {
	b.record("session.get", p)
	return SessionResult{SessionID: p.SessionID}, b.err
}

// GetGrants records the call.
func (b *recordingBackend) GetGrants(ctx context.Context, p GetGrantsParams) (GrantsResult, error) {
	b.record("session.grant.get", p)
	return GrantsResult{Grants: []Grant{}}, b.err
}

// Read records the call.
func (b *recordingBackend) Read(ctx context.Context, p ReadParams) (ReadResult, error) {
	b.record("context.read", p)
	return ReadResult{Items: []ContextEvent{}, BoundarySeq: 0}, b.err
}

// Grep records the call.
func (b *recordingBackend) Grep(ctx context.Context, p GrepParams) (GrepResult, error) {
	b.record("context.grep", p)
	return GrepResult{Matches: []GrepMatch{}}, b.err
}

// Append records the call.
func (b *recordingBackend) Append(ctx context.Context, p AppendParams) (AppendResult, error) {
	b.record("context.append", p)
	return AppendResult{Seq: 1}, b.err
}

// Send records the call.
func (b *recordingBackend) Send(ctx context.Context, p SendParams) (SendResult, error) {
	b.record("context.send", p)
	return SendResult{ReservationID: "r1", Status: "IN_FLIGHT"}, b.err
}

// ListTickets records the call.
func (b *recordingBackend) ListTickets(ctx context.Context, p ListTicketsParams) (ListTicketsResult, error) {
	b.record("approval.list", p)
	return ListTicketsResult{Items: []Ticket{}}, b.err
}

// Decide records the call.
func (b *recordingBackend) Decide(ctx context.Context, p DecideParams) (DecideResult, error) {
	b.record("approval.decide", p)
	return DecideResult{TicketID: p.TicketID, Status: "approved"}, b.err
}

// Cat records the call.
func (b *recordingBackend) Cat(ctx context.Context, p CatParams) (CatResult, error) {
	b.record("fs_cat", p)
	return CatResult{ContentBase64: "AA=="}, b.err
}

// SedRange records the call.
func (b *recordingBackend) SedRange(ctx context.Context, p SedRangeParams) (SedRangeResult, error) {
	b.record("fs_sed_r", p)
	return SedRangeResult{Lines: []string{}, TotalLines: 0}, b.err
}

// MetaList records the call.
func (b *recordingBackend) MetaList(ctx context.Context, p MetaListParams) (json.RawMessage, error) {
	b.record("meta.list", p)
	return json.RawMessage(`{"items":[]}`), b.err
}

// MetaUpsert records the call.
func (b *recordingBackend) MetaUpsert(ctx context.Context, p MetaUpsertParams) (json.RawMessage, error) {
	b.record("meta.upsert", p)
	return json.RawMessage(`{"ok":true}`), b.err
}

// MetaAddRoot records the call.
func (b *recordingBackend) MetaAddRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	b.record("meta.roots.add", p)
	return json.RawMessage(`{"ok":true}`), b.err
}

// MetaRemoveRoot records the call.
func (b *recordingBackend) MetaRemoveRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	b.record("meta.roots.remove", p)
	return json.RawMessage(`{"ok":true}`), b.err
}

func (b *recordingBackend) BranchHead(ctx context.Context, p BranchHeadParams) (BranchHeadResult, error) {
	b.record("branch.head", p)
	return BranchHeadResult{BranchID: p.BranchID, HeadSnapID: "s1", VersionSeq: 1, Hlc: Hlc{}}, b.err
}

func (b *recordingBackend) SnapshotGet(ctx context.Context, p SnapshotGetParams) (SnapshotGetResult, error) {
	b.record("snapshot.get", p)
	return SnapshotGetResult{SnapID: p.SnapID, WPID: "w1", RootTreeSHA256: "00", Hlc: Hlc{}}, b.err
}

func (b *recordingBackend) TreeList(ctx context.Context, p TreeListParams) (TreeListResult, error) {
	b.record("tree.list", p)
	return TreeListResult{Items: []TreeEntry{}}, b.err
}

func (b *recordingBackend) TraceQuery(ctx context.Context, p TraceQueryParams) (TraceQueryResult, error) {
	b.record("trace.query", p)
	return TraceQueryResult{Items: []SpanRow{}, Events: []SpanEventRow{}}, b.err
}

func (b *recordingBackend) FsGrep(ctx context.Context, p FsGrepParams) (FsGrepResult, error) {
	b.record("fs.grep", p)
	return FsGrepResult{Items: []FsGrepHit{}}, b.err
}

// record stores the method name and the raw params it received.
func (b *recordingBackend) record(method string, params any) {
	b.called = method
	if raw, err := json.Marshal(params); err == nil {
		b.lastCall = raw
	}
}
